#!/bin/sh
# Regenerates ../golden from the original Express/Bun implementation.
#
# Run it with Bun on musl (Alpine), like production: Math.sin and friends come
# from the system libm, and glibc's results differ from musl's in the last bit.
#   docker run --rm -v "$PWD/..:/w" -w /w/reference oven/bun:alpine ./generate.sh
# or point BUN at a musl build of Bun.
set -eu
cd "$(dirname "$0")"
BUN=${BUN:-bun}

$BUN install
$BUN gen-units.js

root=$(mktemp -d)
trap 'kill $pid 2>/dev/null || true; rm -rf "$root"' EXIT
cp -R src "$root/src"
ln -s "$PWD/node_modules" "$root/node_modules"

port=3999
for group in dev pop; do
  if [ "$group" = pop ]; then
    export POP_ID=sin1
  fi
  PORT=$port $BUN --preload "$PWD/preload.js" "$root/src/index.ts" &
  pid=$!
  sleep 1
  $BUN gen-http.js "$port" "$group"
  kill $pid
  wait $pid 2>/dev/null || true
done
