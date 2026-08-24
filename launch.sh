#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"

go build -o dkvs .

# Kill all shards on exit / Ctrl+C
trap 'kill 0' EXIT

mkdir -p data

./dkvs -db-location=data/moscow.db -config-file=sharding.toml -shard=Moscow &
./dkvs -db-location=data/minsk.db  -config-file=sharding.toml -shard=Minsk &
./dkvs -db-location=data/kiev.db   -config-file=sharding.toml -shard=Kiev &

wait
