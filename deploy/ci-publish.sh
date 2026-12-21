#!/bin/sh
set -eu
: "${RELEASE_TAG:?Missing version tag}"
: "${PLUS_NPMRC_CONTENT:?Missing Plus registry credentials}"
: "${REGISTRY_TOKEN:?Set REGISTRY_TOKEN to a Forgejo token with write:package}"
: "${REGISTRY_USER:?Missing Forgejo username}"
version=${RELEASE_TAG#v}
printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$' || exit 2
registry=git.pdnode.com
prefix=$registry/pdnode/chatroom
revision=$(git rev-parse HEAD)
umask 077
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export DOCKER_CONFIG="$work"
printf '%s\n' "$PLUS_NPMRC_CONTENT" | sh deploy/plus-npmrc.sh > "$work/npmrc"
unset PLUS_NPMRC_CONTENT
printf '%s' "$REGISTRY_TOKEN" | docker login "$registry" -u "$REGISTRY_USER" --password-stdin
unset REGISTRY_TOKEN
for target in api web; do
  docker buildx build --load --target "$target" --secret "id=npmrc,src=$work/npmrc" \
    --label org.opencontainers.image.source=https://git.pdnode.com/Pdnode/ChatRooM-dotnet \
    --label "org.opencontainers.image.revision=$revision" \
    --label "org.opencontainers.image.version=$version" \
    -t "$prefix-$target:$revision" .
done
for tag in "$version" latest; do
  case "$version:$tag" in *-*:latest) continue ;; esac
  for target in api web; do
    image=$prefix-$target
    docker tag "$image:$revision" "$image:$tag"
    docker push "$image:$tag"
  done
done
