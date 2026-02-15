#!/usr/bin/env bash

set -e

SERVICE=$1
DB_USER=$2
DB_PASS=$3
ACTION=$4
STEPS=$5

DOCKER_NETWORK="audio-archive_audio-archive-network"

MIGRATIONS_PATH="$(pwd)/services/${SERVICE}-service/migrations"
CONN_STRING="postgres://${DB_USER}:${DB_PASS}@${SERVICE}-postgres:5432/postgres?sslmode=disable"

docker run --rm \
  -v "$MIGRATIONS_PATH:/migrations" \
  --network $DOCKER_NETWORK \
  migrate/migrate \
  -path=/migrations \
  -database="$CONN_STRING" \
  $ACTION ${STEPS}
