# HydraSync

Go application for synchronizing data between PostgreSQL and MySQL databases, with multi-schema support and flexible configuration.

## Purpose

Synchronize schema tables from a **remote DB** to a **local DB**, allowing:
- **Multi-Engine Support**: Synchronizes between Postgres and MySQL interchangeably.
- Define which schemas to synchronize.
- Exclude specific tables.
- Apply specific `WHERE` filters to individual tables.
- Parallel processing for high performance.

## Technologies

| Technology | Usage |
|------------|-------|
| **Go 1.22** | Main language |
| **PostgreSQL 16** | Default database |
| **MySQL 8** | Additional engine support |
| **Docker Compose** | Container orchestration |
| **logr** | Structured logging |
| **YAML** | Schema configuration |

## Project Structure (Standard Go Layout)

```
hydrasync/
├── cmd/
│   └── sync-server/
│       └── main.go         # Entry point
├── internal/
│   ├── api/                # HTTP Handlers
│   ├── service/            # Business logic
│   ├── repository/         # Data access and synchronization
│   ├── db/                 # Connection and Dialects (Postgres/MySQL)
│   ├── config/             # YAML Loading
│   └── logger/             # Structured logging
├── config.yml              # Schema configuration
├── docker-compose.yml      # Docker services
├── go.mod                  # Go dependencies
└── docs/
    └── FUNCTIONS.md        # Function documentation
```

## Configuration

### Environment Variables (.env)

Copy the example file and configure:

```bash
cp .env-example .env
```

| Variable | Default | Description |
|----------|---------|-------------|
| `REMOTE_DB_TYPE` | postgres | Source engine (postgres/mysql) |
| `REMOTE_DB_HOST` | - | Remote DB host |
| `REMOTE_DB_PORT` | 5432 | Remote DB port |
| `LOCAL_DB_TYPE` | postgres | Destination engine (postgres/mysql) |
| `LOCAL_DB_HOST` | db | Local DB host |
| `LOCAL_DB_PORT` | 5432 | Local DB port |

## Performance

The application includes advanced optimizations:

- **Generics**: Implementation of a generic worker pool for any type of task.
- **Parallel Workers**: Efficient use of goroutines with life cycle control through `context`.
- **Batch Inserts**: Configurable number of rows per INSERT (default 1000) with conflict handling (`ON CONFLICT` / `ON DUPLICATE KEY`).
- **Dialects**: Complete abstraction of the database engine.
- **Backpressure**: Flow control in channels to avoid memory saturation.
- **Observability**: Structured logs with `duration_ms` per table.

## Development

```bash
# Run tests
go test ./...

# Spin up full environment
docker-compose up -d
```

## License

MIT
