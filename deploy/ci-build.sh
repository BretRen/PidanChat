#!/bin/sh
set -eu
target=${1:?Expected api-check, web-check, api or web}
case "$target" in
  api-check|web-check) set -- --output type=cacheonly ;;
  api|web) set -- --load --tag "pidanchat-$target:${GIT_COMMIT:?Missing Git revision}" ;;
  *) exit 2 ;;
esac
docker buildx build --progress=plain --target "$target" \
  --secret "id=npmrc,src=${PLUS_NPMRC:?Missing npmrc file}" "$@" .
