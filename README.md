# DB-Sync

Aplicación Go para sincronizar datos entre bases de datos PostgreSQL, con soporte multi-schema y configuración flexible.

## Finalidad

Sincronizar tablas de un schema desde una **BD remota** hacia una **BD local**, permitiendo:
- Definir qué schemas sincronizar
- Excluir tablas específicas
- Aplicar filtros `WHERE` a tablas individuales
- Procesamiento paralelo para alta performance

## Tecnologías

| Tecnología | Uso |
|------------|-----|
| **Go 1.22** | Lenguaje principal |
| **PostgreSQL 16** | Base de datos |
| **Docker Compose** | Orquestación de contenedores |
| **logr** | Logging estructurado |
| **YAML** | Configuración de schemas |

## Estructura del Proyecto

```
db-stack/
├── main.go                 # Punto de entrada, servidor HTTP
├── config.yml              # Configuración de schemas
├── docker-compose.yml      # Servicios Docker
├── go.mod                  # Dependencias Go
│
├── config/
│   └── config.go           # Carga de configuración YAML
│
├── db/
│   └── connection.go       # Conexiones a BD remota/local
│
├── handlers/
│   └── schema_handler.go   # Handler HTTP para /sync/{schema}
│
├── services/
│   └── sync.go             # Lógica de sincronización
│
├── utils/
│   └── tables.go           # Funciones de BD optimizadas
│
├── logger/
│   └── logger.go           # Logging estructurado con logr
│
├── init-db/
│   └── struct.sql          # Estructura de la base de datos
│   └── init-db.sh          # Script para cargar estructura
│
└── docs/
    └── FUNCTIONS.md        # Documentación de funciones
```

> ⚠️ El archivo `struct.sql` está en `.gitignore` y no se commitea al repositorio.

## Configuración

### config.yml

```yaml
schemas:
  sam:
    excluded:
      - audit_consulta
      - sis_usuario_acc
    filters:
      sis_grupo: "WHERE gru_id = 1"
      sis_usuario_sistema: "WHERE usr_id = 100"

  fin:
    excluded: []
    filters: {}

  public:
    excluded: []
    filters: {}
```

### Variables de Entorno (.env)

Copiar el archivo de ejemplo y configurar:

```bash
cp .env-example .env
```

| Variable | Default | Descripción |
|----------|---------|-------------|
| `POSTGRES_USER` | myuser | Usuario PostgreSQL |
| `POSTGRES_PASSWORD` | mypassword | Password PostgreSQL |
| `POSTGRES_DB` | mydb | BD principal |
| `REMOTE_DB_HOST` | db | Host BD remota |
| `REMOTE_DB_PORT` | 5432 | Puerto BD remota |
| `REMOTE_DB_USER` | myuser | Usuario BD remota |
| `REMOTE_DB_PASSWORD` | mypassword | Password BD remota |
| `REMOTE_DB_NAME` | mydb2 | Nombre BD remota |
| `LOCAL_DB_HOST` | db | Host BD local |
| `LOCAL_DB_PORT` | 5432 | Puerto BD local |
| `LOCAL_DB_USER` | myuser | Usuario BD local |
| `LOCAL_DB_PASSWORD` | mypassword | Password BD local |
| `LOCAL_DB_NAME` | mydb | Nombre BD local |

> ⚠️ El archivo `.env` está en `.gitignore` y no se commitea al repositorio.

## Uso

### Iniciar con Docker Compose

```bash
# Levantar todos los servicios
docker-compose up -d

# Ver logs de la aplicación
docker-compose logs -f go-app
```

### Endpoints

| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/sync/{schema}` | Sincroniza un schema (sam, fin, public) |
| GET | `/health` | Health check |

### Ejemplos

```bash
# Sincronizar schema SAM
curl http://localhost:8081/sync/sam

# Sincronizar schema FIN
curl http://localhost:8081/sync/fin

# Health check
curl http://localhost:8081/health
```

### Respuestas

**Éxito:**
```json
{
  "status": "success",
  "schema": "fin",
  "message": "Sincronizadas: 45 tablas (12500 filas), Ignoradas: 0, Errores: 0"
}
```

**Error:**
```json
{
  "status": "error",
  "schema": "fin",
  "error": "no se pudo conectar a BD remota: ..."
}
```

## Performance

La aplicación incluye optimizaciones para grandes volúmenes de datos:

- **Workers paralelos**: Usa `runtime.NumCPU()` goroutines
- **Batch inserts**: 1000 filas por INSERT
- **Buffers de canal**: Evita bloqueos entre workers
- **Transacciones**: Una transacción por tabla
- **strings.Builder**: Construcción eficiente de queries

## Logging

Niveles de verbosity (se configura en `main.go`):
- `0` = Info (default)
- `1` = Debug
- `2` = Trace

Ejemplo de output:
```
2026/01/17 20:40:00 main "msg"="Servidor iniciado" "port"=":8081"
2026/01/17 20:40:05 sync "msg"="Iniciando sincronización" "schema"="fin" "tablas"=45
2026/01/17 20:40:06 sync "msg"="Tabla sincronizada" "schema"="fin" "table"="muni_oficina" "rows"=150
```

## Desarrollo

```bash
# Entrar al contenedor
docker-compose exec go-app bash

# Ejecutar tests
go test ./...

# Build
go build -o db-sync .
```

## Limpiar y Reiniciar

Si necesitas empezar de cero (borrar datos y recrear BDs):

```bash
# Detener todos los contenedores
docker-compose down

# Detener y eliminar volúmenes (BORRA TODOS LOS DATOS)
docker-compose down -v

# Reconstruir y levantar desde cero
docker-compose up -d --build

# Ver logs para confirmar que todo arrancó
docker-compose logs -f
```

### Reiniciar solo la app Go

```bash
# Reiniciar solo el contenedor de Go
docker-compose restart go-app

# O recrear con cambios en docker-compose.yml
docker-compose up -d go-app
```

### Limpiar imágenes y cache

```bash
# Eliminar contenedores, volúmenes e imágenes
docker-compose down -v --rmi all

# Limpiar cache de Docker (opcional)
docker system prune -f
```

## Licencia

MIT
