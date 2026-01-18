# Documentación de Funciones - DB-Sync

## Paquete `logger`

### `Init`

```go
func Init(verbosity int)
```

**Propósito:** Inicializa el logger global con el nivel de verbosity especificado.

**Parámetros:**
- `verbosity`: Nivel de detalle (0=info, 1=debug, 2=trace)

---

### `Get`

```go
func Get() logr.Logger
```

**Propósito:** Retorna el logger global. Si no fue inicializado, lo inicializa con verbosity 0.

---

### `WithName`

```go
func WithName(name string) logr.Logger
```

**Propósito:** Retorna un logger con nombre para identificar el componente.

**Ejemplo:**
```go
log := logger.WithName("sync")
log.Info("mensaje")  // Output: sync "msg"="mensaje"
```

---

### `WithValues`

```go
func WithValues(keysAndValues ...interface{}) logr.Logger
```

**Propósito:** Retorna un logger con valores adicionales que se incluyen en cada mensaje.

**Ejemplo:**
```go
log := logger.WithValues("schema", "sam")
log.Info("sync")  // Output: "msg"="sync" "schema"="sam"
```

---

## Paquete `config`

### Tipos

```go
type SchemaConfig struct {
    Excluded []string          `yaml:"excluded"`
    Filters  map[string]string `yaml:"filters"`
}

type Config struct {
    Schemas map[string]SchemaConfig `yaml:"schemas"`
}
```

---

### `Load`

```go
func Load(path string) error
```

**Propósito:** Carga la configuración desde un archivo YAML.

**Parámetros:**
- `path`: Ruta al archivo (ej: `"config.yml"`)

---

### `GetSchemaConfig`

```go
func GetSchemaConfig(schema string) (SchemaConfig, bool)
```

**Propósito:** Obtiene la configuración de un schema específico.

**Retorna:**
- `SchemaConfig`: Configuración del schema
- `bool`: `true` si existe, `false` si no

---

### `GetAvailableSchemas`

```go
func GetAvailableSchemas() []string
```

**Propósito:** Retorna los nombres de todos los schemas configurados.

---

### `SchemaConfig.IsTableExcluded`

```go
func (sc SchemaConfig) IsTableExcluded(table string) bool
```

**Propósito:** Verifica si una tabla está en la lista de excluidas.

---

### `SchemaConfig.GetTableFilter`

```go
func (sc SchemaConfig) GetTableFilter(table string) string
```

**Propósito:** Obtiene el filtro WHERE para una tabla (vacío si no tiene).

---

## Paquete `utils`

### Constantes

```go
const (
    DefaultWorkers = 0      // 0 = auto (runtime.NumCPU())
    BatchSize      = 1000   // Filas por batch insert
    ChannelBuffer  = 25     // Buffer del canal de workers
)
```

---

### `GetSchemaTables`

```go
func GetSchemaTables(ctx context.Context, db *sql.DB, schema string) ([]string, error)
```

**Propósito:** Obtiene la lista de tablas (`BASE TABLE`) de un schema.

**Query:**
```sql
SELECT table_name FROM information_schema.tables 
WHERE table_schema = $1 AND table_type = 'BASE TABLE'
```

---

### `SyncTableOptimized`

```go
func SyncTableOptimized(ctx context.Context, remoteDB, localDB *sql.DB, schema, table, filter string) (int, error)
```

**Propósito:** Sincroniza una tabla con batch inserts optimizados.

**Flujo:**
1. SELECT desde BD remota (con filtro si aplica)
2. DELETE en BD local (si no hay filtro)
3. Acumula filas en batch de 1000
4. INSERT batch con `ON CONFLICT DO NOTHING`
5. Commit transacción

---

### `executeBatchInsert`

```go
func executeBatchInsert(ctx context.Context, tx *sql.Tx, schema, table string, columns []string, batch [][]interface{}) error
```

**Propósito:** Ejecuta INSERT con múltiples VALUES en un solo query.

**Query generado:**
```sql
INSERT INTO schema.table (col1, col2) 
VALUES ($1, $2), ($3, $4), ...
ON CONFLICT DO NOTHING
```

---

### `SyncTablesParallel`

```go
func SyncTablesParallel(ctx context.Context, remoteDB, localDB *sql.DB, tasks []TableTask, numWorkers int) []SyncResult
```

**Propósito:** Sincroniza múltiples tablas en paralelo con goroutines.

**Arquitectura:**
```
Main ──► taskChan ──┬──► Worker 1 ──┐
                    ├──► Worker 2 ──┼──► resultChan ──► Main
                    └──► Worker N ──┘
```

---

## Paquete `services`

### `Sync`

```go
func Sync(ctx context.Context, dbManager *db.DBManager, schema string) (string, error)
```

**Propósito:** Punto de entrada para sincronizar un schema completo.

**Flujo:**
1. Obtiene configuración del schema desde YAML
2. Verifica conexiones a BD
3. Lista tablas del schema
4. Filtra excluidas y construye tareas
5. Ejecuta `SyncTablesParallel`
6. Retorna resumen de resultados

---

## Paquete `db`

### `DBManager`

```go
type DBManager struct {
    Remote *sql.DB  // BD origen (mydb2)
    Local  *sql.DB  // BD destino (mydb)
}
```

---

### `NewDBManager`

```go
func NewDBManager() (*DBManager, error)
```

**Propósito:** Crea conexiones a BD remota y local usando variables de entorno.

---

### `Close`

```go
func (m *DBManager) Close()
```

**Propósito:** Cierra ambas conexiones.

---

## Paquete `handlers`

### `SyncHandler`

```go
func (h *SchemaHandler) SyncHandler(w http.ResponseWriter, r *http.Request)
```

**Propósito:** Handler HTTP para `GET /sync/{schema}`.

**Respuestas:**
- `200 OK`: Sincronización exitosa
- `400 Bad Request`: Schema no configurado
- `500 Internal Error`: Error durante sincronización

---

## Diagrama de Flujo Completo

```
┌─────────────────────────────────────────────────────────────────┐
│                     GET /sync/fin                               │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                  handlers.SyncHandler()                         │
│  - Valida schema existe en config.yml                           │
│  - Llama a services.Sync()                                      │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    services.Sync()                              │
│  - config.GetSchemaConfig("fin")                                │
│  - utils.GetSchemaTables() → lista de tablas                    │
│  - Filtra excluidas, aplica filters                             │
│  - Construye []TableTask                                        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│               utils.SyncTablesParallel()                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                       │
│  │ Worker 0 │  │ Worker 1 │  │ Worker N │  (N = NumCPU)         │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                       │
│       │             │             │                             │
│       ▼             ▼             ▼                             │
│  ┌─────────────────────────────────────┐                        │
│  │   utils.SyncTableOptimized()        │                        │
│  │  - SELECT * FROM remota.tabla       │                        │
│  │  - Batch 1000 filas                 │                        │
│  │  - INSERT INTO local.tabla          │                        │
│  └─────────────────────────────────────┘                        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Respuesta JSON                              │
│  {"status":"success","schema":"fin","message":"..."}            │
└─────────────────────────────────────────────────────────────────┘
```

---

## Logging Levels

| Level | Método | Cuándo usar |
|-------|--------|-------------|
| Info | `log.Info()` | Eventos importantes (inicio, fin, totales) |
| Error | `log.Error()` | Errores que requieren atención |
| Debug | `log.V(1).Info()` | Detalles de operaciones |
| Trace | `log.V(2).Info()` | Cada batch, cada fila (muy verbose) |
