#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8091}"
EMAIL="smoke-$(date +%s)@test.local"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

echo "Smoke E2E em $BASE_URL"

health=$(curl -sf "$BASE_URL/health") || fail "GET /health"
echo "$health" | grep -q '"status":"ok"' || fail "health: $health"
echo "OK  /health"

code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/auth/me")
[[ "$code" == "401" ]] || fail "/auth/me sem token deveria ser 401, veio $code"
echo "OK  /api/v1/auth/me sem token (401)"

reg=$(curl -sf -X POST "$BASE_URL/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"Smoke\",\"email\":\"$EMAIL\",\"password\":\"Pass123!\"}") || fail "register"
token=$(echo "$reg" | sed -n 's/.*"accessToken":"\([^"]*\)".*/\1/p')
[[ -n "$token" ]] || fail "register sem accessToken"
echo "OK  register"

code=$(curl -s -o /dev/null -w "%{http_code}" -H "Authorization: Bearer $token" "$BASE_URL/api/v1/auth/me")
[[ "$code" == "200" ]] || fail "/auth/me com token deveria ser 200, veio $code"
echo "OK  /api/v1/auth/me com token (200)"

if [[ "$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/swagger/index.html")" == "200" ]]; then
  code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/swagger/doc.json")
  [[ "$code" == "200" ]] || fail "swagger doc.json HTTP $code"
  echo "OK  swagger"
else
  echo "SKIP swagger (APP_ENV diferente de development)"
fi

echo "Smoke E2E concluído."
