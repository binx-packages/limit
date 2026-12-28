#!/bin/sh
# Tests the store against a real Redis, in a container of its own on
# 127.0.0.1:21790 that is removed at the end, then runs the example. Another
# version: REDIS_IMAGE=redis:6.2-alpine ./test.sh
set -eu
cd "$(dirname "$0")"

name=binx-limit-redis-$$
trap 'docker rm -fv "$name" >/dev/null 2>&1' EXIT
docker run -d --name "$name" -p 127.0.0.1:21790:6379 "${REDIS_IMAGE:-redis:7.4-alpine}" \
  redis-server --save "" --appendonly no >/dev/null
i=0
until docker exec "$name" redis-cli ping 2>/dev/null | grep -q PONG; do
  i=$((i + 1)); [ "$i" -gt 60 ] && { docker logs "$name"; exit 1; }
  sleep 0.5
done

export REDIS_URL=redis://127.0.0.1:21790
${BINX:-binx} test tests "$@"
${BINX:-binx} run servers.bx
