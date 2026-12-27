#!/bin/sh
set -eu
cd "$(dirname "$0")"
exec docker compose up -d --no-build --pull never --no-deps --force-recreate demo
