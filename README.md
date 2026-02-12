# DB-Sync

Aplicación Go para sincronizar datos entre bases de datos PostgreSQL y MySQL, con soporte multi-schema y configuración flexible.

## Finalidad

Sincronizar tablas de un schema desde una **BD remota** hacia una **BD local**, permitiendo:
- **Soporte Multi-Motor**: Sincroniza entre Postgres y MySQL indistintamente.
- Definir qué schemas sincronizar.
- Excluir tablas específicas.
- Aplicar filtros `WHERE` a tablas individuales.
- Procesamiento paralelo para alta performance.

## Tecnologías

| Tecnología | Uso |
|------------|-----|
| **Go 1.22** | Lenguaje principal |
| **PostgreSQL 16** | Base de datos por defecto |
| **MySQL 8** | Soporte adicional de motor |
| **Docker Compose** | Orquestación de contenedores |
| **logr** | Logging estructurado |
| **YAML** | Configuración de schemas |

## Estructura del Proyecto (Standard Go Layout)

```
db-stack/
├── cmd/
│   └── sync-server/
│       └── main.go         # Punto de entrada
├── internal/
│   ├── api/                # Handlers HTTP
│   ├── service/            # Lógica de negocio
│   ├── repository/         # Acceso a datos y sincronización
│   ├── db/                 # Conexión y Dialectos (Postgres/MySQL)
│   ├── config/             # Carga de YAML
│   └── logger/             # Logging estructurado
├── config.yml              # Configuración de schemas
├── docker-compose.yml      # Servicios Docker
├── go.mod                  # Dependencias Go
└── docs/
    └── FUNCTIONS.md        # Documentación de funciones
```

## Configuración

### variables de entorno (.env)

Copiar el archivo de ejemplo y configurar:

```bash
cp .env-example .env
```

| Variable | Default | Descripción |
|----------|---------|-------------|
| `REMOTE_DB_TYPE` | postgres | Motor origen (postgres/mysql) |
| `REMOTE_DB_HOST` | - | Host BD remota |
| `REMOTE_DB_PORT` | 5432 | Puerto BD remota |
| `LOCAL_DB_TYPE` | postgres | Motor destino (postgres/mysql) |
| `LOCAL_DB_HOST` | db | Host BD local |
| `LOCAL_DB_PORT` | 5432 | Puerto BD local |

## Performance

La aplicación incluye optimizaciones avanzadas:

- **Generics**: Implementación de un worker pool genérico para cualquier tipo de tarea.
- **Workers paralelos**: Uso eficiente de goroutines con control de ciclo de vida mediante `context`.
- **Batch inserts**: 1000 filas por INSERT con manejo de conflictos (`ON CONFLICT` / `ON DUPLICATE KEY`).
- **Dialectos**: Abstracción total del motor de base de datos.
- **Backpressure**: Control de flujo en canales para evitar saturación de memoria.

## Desarrollo

```bash
# Ejecutar tests
go test ./...

# Levantar entorno completo
docker-compose up -d
```

## Licencia

MIT
