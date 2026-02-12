# Documentación de Funciones - DB-Sync (v2)

## Arquitectura de Capas

El proyecto sigue una estructura de **Limpia / Por Capas**:
1. **API**: Handlers HTTP y contratos de entrada/salida.
2. **Service**: Orquestación de la lógica de negocio.
3. **Repository**: Operaciones de bajo nivel sobre la base de datos.
4. **DB**: Infraestructura, conexiones y dialectos.

---

## Paquete `db`

### `Dialect` (Interfaz)
Define el comportamiento específico de cada motor de base de datos.
- `GetDSN(cfg ConnectionConfig) string`: Genera el connection string.
- `GetTablesQuery(schema string) (string, []any)`: Query para listar tablas.
- `Placeholder(i int) string`: Estilo de parámetros ($1, ?).
- `QuoteIdentifier(name string) string`: Commillas para nombres de tablas/columnas.

### `DBManager` (Interfaz)
Abstrae el manejo de las conexiones remota y local.
- `Remote()`: Retorna el `*sql.DB` de origen.
- `Local()`: Retorna el `*sql.DB` de destino.
- `RemoteDialect()` / `LocalDialect()`: Retorna el dialecto de cada conexión.

---

## Paquete `repository`

### `ProcessParallel[T, R any]` (Genérico)
Worker pool genérico sincronizado con `context.Context`.
- Soporta cancelación inmediata.
- Maneja `backpressure` mediante canales.
- Retorna resultados parciales si el contexto expira.

---

## Paquete `service`

### `SyncService`
Orquestador que utiliza el `DBManager` y el `ConfigProvider` para ejecutar la sincronización.
- Valida la existencia del schema en la configuración.
- Obtiene la lista de tablas mediante el dialecto correspondiente.
- Lanza el proceso paralelo de sincronización.

---

## Paquete `api`

### `Response[T any]` (Genérico)
Contrato estándar para todas las respuestas de la API.
```json
{
  "status": "success",
  "data": { ... },
  "duration": "1s"
}
```

---

## Flujo de Datos

1. `api.SyncHandler` recibe el request.
2. `service.Sync` orquesta la validación y obtención de tablas.
3. `repository.ProcessParallel` distribuye las tareas entre workers.
4. `repository.SyncTableOptimized` ejecuta la transferencia usando `db.Dialect`.

---

## Arquitectura de Flujo

```
┌─────────────────────────────────────────────────────────────────┐
│                     GET /sync/{schema}                          │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    api.SyncHandler()                            │
│  - Valida schema existe en config.yml                           │
│  - Ejecuta service.Sync()                                       │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    service.Sync()                               │
│  - Obtiene config.GetSchemaConfig()                             │
│  - repository.GetSchemaTables() → lista de tablas               │
│  - Filtra excluidas, aplica filters                             │
│  - Ejecuta repository.SyncTablesParallel()                      │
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
│  │  - SELECT usando remote db.Dialect   │                        │
│  │  - Batching de 1000 filas            │                        │
│  │  - INSERT usando local db.Dialect    │                        │
│  └─────────────────────────────────────┘                        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Respuesta JSON                              │
│  {"status":"success","data":"{schema}","message":"..."}         │
└─────────────────────────────────────────────────────────────────┘
```
