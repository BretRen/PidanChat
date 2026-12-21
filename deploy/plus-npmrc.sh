#!/bin/sh
# Read from stdin so credentials never appear in process arguments or logs.
set -eu
awk '
{
  sub(/\r$/, "")
  sub(/^[[:space:]]+/, "")
  sub(/[[:space:]]+$/, "")
  if ($0 == "" || /^[#;]/) next
  lines++
  if (sub(/^\/\/plus\.adonisjs\.com\/registry\/:_authToken[[:space:]]*=[[:space:]]*/, "")) {
    matches++
    token = $0
  } else if (lines == 1 && /^[A-Za-z0-9._~+\/-]+=*$/) {
    raw = $0
  }
}
END {
  if (lines == 1 && !matches) token = raw
  if (matches > 1 || token == "" || token ~ /[[:space:]$"\\]/) {
    print "Invalid PLUS_NPMRC. Supply the raw Plus registry token or //plus.adonisjs.com/registry/:_authToken=<token> with a literal value." > "/dev/stderr"
    exit 1
  }
  print "@adonisplus:registry=https://plus.adonisjs.com/registry/"
  print "//plus.adonisjs.com/registry/:_authToken=" token
}'
