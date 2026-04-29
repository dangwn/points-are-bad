#!/bin/bash

docker compose -f local/docker-compose-arm.yml up --build -d

echo "Waiting for postgres to be ready..."
sleep 10
docker compose -f local/docker-compose-arm.yml exec postgres psql -U test -d db -f /dev/stdin < tables_create.sql
