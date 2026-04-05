# Function Documentation - DB-Sync (v2)

## Layered Architecture

The project follows a **Clean / Layered** structure:
1. **API**: HTTP Handlers and input/output contracts.
2. **Service**: Orchestration of business logic.
3. **Repository**: Low-level database operations.
4. **DB**: Infrastructure, connections, and dialects.

---

## `db` Package

### `Dialect` (Interface)
Defines the specific behavior for each database engine.
- `GetDSN(cfg ConnectionConfig) string`: Generates the connection string.
- `GetTablesQuery(schema string) (string, []any)`: Query to list tables.
- `Placeholder(i int) string`: Parameter style ($1, ?).
- `QuoteIdentifier(name string) string`: Quotation for table/column names.

### `DBManager` (Interface)
Abstracts the management of remote and local connections.
- `Remote()`: Returns the source `*sql.DB`.
- `Local()`: Returns the destination `*sql.DB`.
- `RemoteDialect()` / `LocalDialect()`: Returns the dialect of each connection.

---

## `repository` Package

### `ProcessParallel[T, R any]` (Generic)
Generic worker pool synchronized with `context.Context`.
- Supports immediate cancellation.
- Handles `backpressure` through channels.
- Returns partial results if the context expires.

### `SyncTableOptimized`
Executes the transfer using `db.Dialect`.
- Performs optimized batching.
- Reports `duration_ms` in logs.

---

## `service` Package

### `SyncService`
Orchestrator that uses `DBManager` and `ConfigProvider` to execute synchronization.
- Validates the existence of the schema in the configuration.
- Retrieves the list of tables through the corresponding dialect.
- Launches the parallel synchronization process.

---

## `api` Package

### `Response[T any]` (Generic)
Standard contract for all API responses.
```json
{
  "status": "success",
  "data": { ... },
  "duration": "1s"
}
```

---

## Data Flow

1. `api.SyncHandler` receives the request.
2. `service.Sync` orchestrates validation and retrieval of tables.
3. `repository.ProcessParallel` distributes tasks among workers.
4. `repository.SyncTableOptimized` executes the transfer using `db.Dialect`.

---

## Flow Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     GET /sync/{schema}                          │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    api.SyncHandler()                            │
│  - Validates schema exists in config.yml                        │
│  - Executes service.Sync()                                      │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    service.Sync()                               │
│  - Gets config.GetSchemaConfig()                                │
│  - repository.GetSchemaTables() → list of tables                │
│  - Filters excluded, applies filters                             │
│  - Executes repository.SyncTablesParallel()                      │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│            repository.SyncTablesParallel()                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                       │
│  │ Worker 0 │  │ Worker 1 │  │ Worker N │  (Generic Pool)       │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                       │
│       │             │             │                             │
│       ▼             ▼             ▼                             │
│  ┌─────────────────────────────────────┐                        │
│  │   repository.SyncTableOptimized()    │                        │
│  │  - SELECT using remote db.Dialect    │                        │
│  │  - Batching (default 1000 rows)      │                        │
│  │  - INSERT using local db.Dialect     │                        │
│  └─────────────────────────────────────┘                        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     JSON Response                               │
│  {"status":"success","data":"{schema}","message":"..."}         │
└─────────────────────────────────────────────────────────────────┘
```
