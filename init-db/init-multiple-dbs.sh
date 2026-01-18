#!/bin/bash
set -e

# Crear base de datos adicional mydb2
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE mydb2;
    GRANT ALL PRIVILEGES ON DATABASE mydb2 TO $POSTGRES_USER;
EOSQL

echo "Base de datos mydb2 creada exitosamente"