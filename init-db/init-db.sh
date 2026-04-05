#!/bin/bash
set -e

echo "Loading structure from struct.sql..."
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/struct.sql   