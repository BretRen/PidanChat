#!/bin/sh
set -eu
case "${1:-}" in
  install)
    : "${PLUS_NPMRC:?Add the Plus-only npmrc to Actions secrets}"
    auth=$(mktemp)
    trap 'rm -f "$auth"' EXIT
    printf '%s\n' "$PLUS_NPMRC" | sh deploy/plus-npmrc.sh > "$auth"
    unset PLUS_NPMRC
    npm_config_userconfig="$auth" pnpm install --frozen-lockfile
    rm -f "$auth"
    pnpm --dir frontend install --frozen-lockfile
    ;;
  api)
    pnpm run typecheck
    pnpm run lint
    mkdir -p tmp
    NODE_ENV=test HOST=127.0.0.1 PORT=3333 LOG_LEVEL=error \
      APP_KEY="$(openssl rand -hex 32)" APP_URL=http://localhost:3333 FRONTEND_URL=http://localhost:5173 \
      SESSION_DRIVER=memory DB_DATABASE=test.sqlite3 LIMITER_STORE=memory \
      MAIL_MAILER=smtp MAIL_FROM_NAME=CI MAIL_FROM_ADDRESS=ci@example.com \
      SMTP_HOST=localhost SMTP_PORT=1025 SMTP_USERNAME=test SMTP_PASSWORD=test node ace test
    pnpm run build
    ;;
  web)
    pnpm --dir frontend run check
    pnpm --dir frontend run lint
    pnpm --dir frontend run build
    ;;
  verify)
    sh "$0" api &
    api=$!
    sh "$0" web &
    web=$!
    status=0
    wait "$api" || status=1
    wait "$web" || status=1
    exit "$status"
    ;;
  *) echo 'Expected install, api, web or verify' >&2; exit 2 ;;
esac
