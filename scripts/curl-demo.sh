#!/usr/bin/env bash
set -euo pipefail

base_url="${BASE_URL:-http://localhost:8080}"
created="$(curl -fsS -X POST "$base_url/notes" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Architecture","text":"Boundaries"}')"
id="$(printf '%s' "$created" | sed -E 's/.*"id":([0-9]+).*/\1/')"
curl -fsS "$base_url/notes"
curl -fsS "$base_url/notes/$id"
curl -fsS -X PATCH "$base_url/notes/$id" \
  -H 'Content-Type: application/json' \
  -d '{"archived":true}'
curl -sS -o /dev/null -w '%{http_code}\n' -X DELETE "$base_url/notes/$id"
