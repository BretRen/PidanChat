#!/bin/sh
set -eu
case "${1:-}" in
  check) set -- api-check web-check ;;
  build) set -- api web ;;
  *) echo 'Expected check or build' >&2; exit 2 ;;
esac

: "${PLUS_NPMRC_CONTENT:?Set PLUS_NPMRC in Actions secrets}"
GIT_COMMIT=$(git rev-parse HEAD)
umask 077
PLUS_NPMRC=$(mktemp /tmp/pidanchat-npmrc.XXXXXXXX)
export GIT_COMMIT PLUS_NPMRC
trap 'rm -f "$PLUS_NPMRC"' EXIT
printf '%s\n' "$PLUS_NPMRC_CONTENT" | sh deploy/plus-npmrc.sh > "$PLUS_NPMRC"
unset PLUS_NPMRC_CONTENT

sh deploy/ci-build.sh "$1" &
api=$!
sh deploy/ci-build.sh "$2" &
web=$!
status=0
wait "$api" || status=1
wait "$web" || status=1
exit "$status"
