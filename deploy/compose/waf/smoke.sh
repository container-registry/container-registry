#!/usr/bin/env bash
# Tests the Caddy WAF without Harbor, for CI: a stub answers in place of the portal.
# Usage: waf/smoke.sh [IMAGE]. Needs docker. Run test.sh against a real Harbor as well.
set -eu
cd "$(dirname "$0")"
image=${1:-harbor-waf:local}
name=waf-smoke-$$
url=https://localhost:18444
trap 'docker rm -f "$name" "$name-stub" >/dev/null 2>&1 || true; docker network rm "$name" >/dev/null 2>&1 || true' EXIT

waf() { # extra docker options, such as -e WAF_LOGIN_RATE=3
  docker rm -f "$name" >/dev/null 2>&1 || true
  docker run -d --name "$name" --network "$name" -p 127.0.0.1:18444:18444 \
    -e EXT_ENDPOINT="$url" -e WAF_TLS_LINE="tls internal" "$@" \
    -v "$PWD/Caddyfile:/etc/caddy/Caddyfile:ro" \
    -v "$PWD/harbor-crs.conf:/etc/caddy/harbor-crs.conf:ro" "$image" >/dev/null
  for _ in $(seq 60); do
    curl -skf -m 2 -o /dev/null "$url/ready" && return
    sleep 0.5
  done
  docker logs "$name"
  echo "FAIL  the WAF did not start"
  exit 1
}
fail=0
expect() { # want name curl-args...
  local want=$1 text=$2 got
  shift 2
  got=$(curl -sk --path-as-is -m 10 -o /dev/null -w '%{http_code}' "$@")
  if [ "$got" = "$want" ]; then echo "ok    $text ($got)"; else
    echo "FAIL  $text: expected $want, got $got"
    fail=1
  fi
}

docker network create "$name" >/dev/null
# X-Request-Id is how test.sh recognises Harbor, the body is the label it looks up
docker run -d --name "$name-stub" --network "$name" --network-alias portal "$image" \
  caddy respond --listen :8080 --header "X-Request-Id: stub" --body '[{"id":1}]' >/dev/null

waf
HARBOR_PASSWORD=x ./test.sh "$url" --insecure || fail=1

echo "Limits"
waf -e WAF_LOGIN_RATE=3 -e WAF_AUTH_RATE=3
for i in 1 2 3; do expect 200 "sign-in $i of 3" -X POST "$url/c/login"; done
for path in /c/login /c/login/ /c/login.json /c/login%2f //c/login /c/%6cogin; do
  expect 429 "sign-in over the limit, $path" -X POST "$url$path"
done
for i in 1 2 3; do expect 200 "password $i of 3" -H "Authorization: Basic eDp4" "$url/v2/"; done
for scheme in Basic basic BASIC; do
  expect 429 "password over the limit, $scheme" -H "Authorization: $scheme eDp4" "$url/v2/"
done
expect 200 "request without a password" "$url/v2/"
exit $fail
