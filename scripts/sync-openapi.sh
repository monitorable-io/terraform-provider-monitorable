#!/usr/bin/env sh
# Copies the REST v1 contract that production serves into openapi.json. This
# repository is public and the provider is released against production, so the
# live document is the only source: the script takes no other. Run it after an
# API change is live and commit the result; internal/client/contract_test.go
# then shows which client calls no longer match.
set -eu
url=https://api.monitorable.io/openapi.json
if [ $# -ne 0 ]; then
  echo "sync-openapi: takes no arguments; the only source is $url" >&2
  exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
curl -fsS --max-time 30 -o "$tmp" "$url"
if ! grep -q '"openapi": *"3' "$tmp"; then
  echo "sync-openapi: $url did not answer an OpenAPI 3 document" >&2
  exit 1
fi
# cat, not mv: openapi.json keeps its file mode.
cat "$tmp" > "$root/openapi.json"
echo "sync-openapi: copied $url"
