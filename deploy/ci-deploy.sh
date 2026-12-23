#!/bin/sh
set -eu
: "${PIDANCHAT_ENV_FILE:?Missing production configuration}"
: "${GIT_COMMIT:?Missing Git revision}"
docker compose -p "${PIDANCHAT_PROJECT:-pidanchat}" -f compose.yaml -f deploy/compose.ci.yaml \
  up --detach --no-build --pull never
base="http://127.0.0.1:${WEB_PORT:-8080}"
attempt=1
while [ "$attempt" -le 20 ]; do
  if curl -fs --max-time 5 "$base/api/v1/password-policy" -o /dev/null &&
    curl -fs --max-time 5 "$base/" -o /dev/null; then
    echo "Web and API ready at $base"
    exit 0
  fi
  sleep 2
  attempt=$((attempt + 1))
done
echo "Web or API failed to become ready at $base" >&2
exit 1
