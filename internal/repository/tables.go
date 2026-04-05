package repository

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"db-sync/internal/db"
	"db-sync/internal/logger"
)

const (
	// Número de workers paralelos (basado en CPUs disponibles)
	DefaultWorkers = 0 // 0 = auto (runtime.NumCPU())
	// Buffer del canal de trabajo
	ChannelBuffer = 25
)

// GetSchemaTables obtiene todas las tablas de un schema específico usando el dialecto
func GetSchemaTables(ctx context.Context, d db.Dialect, sqlDB *sql.DB, schema string) ([]string, error) {
	log := logger.WithName("utils").WithValues("schema", schema)

	query, args := d.GetTablesQuery(schema)

	rows, err := sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		log.Error(err, "Error obteniendo tablas")
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			log.Error(err, "Error escaneando tabla")
			return nil, err
		}
		tables = append(tables, table)
	}

	log.V(1).Info("Tablas obtenidas", "count", len(tables))
	return tables, rows.Err()
}

// Result es una estructura genérica para representar el resultado de una operación que puede fallar.
type Result[T any] struct {
	Value T
	Error error
}

// TableSyncInfo contiene información sobre el resultado de sincronización de una tabla.
type TableSyncInfo struct {
	Table    string
	RowCount int
}

// SyncTableOptimized sincroniza una tabla con optimizaciones de performance
func SyncTableOptimized(ctx context.Context, remoteDialect, localDialect db.Dialect, remoteDB, localDB *sql.DB, schema, table, filter string, batchSize int) Result[TableSyncInfo] {
	start := time.Now()
	log := logger.WithName("sync").WithValues("schema", schema, "table", table)
	res := Result[TableSyncInfo]{Value: TableSyncInfo{Table: table}}

	remoteTable := remoteDialect.QuoteIdentifier(schema) + "." + remoteDialect.QuoteIdentifier(table)
	localTable := localDialect.QuoteIdentifier(schema) + "." + localDialect.QuoteIdentifier(table)

	// Construir query con filtro si aplica
	query := fmt.Sprintf("SELECT * FROM %s", remoteTable)
	if filter != "" {
		query = fmt.Sprintf("%s %s", query, filter)
		log.V(1).Info("Aplicando filtro", "filter", filter)
	}

	// Obtener datos de BD remota
	rows, err := remoteDB.QueryContext(ctx, query)
	if err != nil {
		log.Error(err, "Error leyendo datos de BD remota")
		res.Error = fmt.Errorf("error leyendo datos: %w", err)
		return res
	}
	defer rows.Close()

	// Obtener columnas
	columns, err := rows.Columns()
	if err != nil {
		log.Error(err, "Error obteniendo columnas")
		res.Error = fmt.Errorf("error obteniendo columnas: %w", err)
		return res
	}

	if len(columns) == 0 {
		log.V(1).Info("Tabla sin columnas, ignorando")
		return res
	}

	// Iniciar transacción en BD local
	tx, err := localDB.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err, "Error iniciando transacción")
		res.Error = fmt.Errorf("error iniciando transacción: %w", err)
		return res
	}
	defer tx.Rollback()

	// Limpiar tabla local antes de insertar
	if filter == "" {
		_, err = tx.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", localTable))
		if err != nil {
			log.Error(err, "Error limpiando tabla")
			res.Error = fmt.Errorf("error limpiando tabla: %w", err)
			return res
		}
		log.V(1).Info("Tabla limpiada")
	}

	// Preparar batch insert
	rowCount := 0
	batch := make([][]interface{}, 0, batchSize)

	for rows.Next() {
		// Preparar para escanear valores dinámicamente
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			log.Error(err, "Error escaneando fila")
			res.Error = fmt.Errorf("error escaneando fila: %w", err)
			return res
		}

		batch = append(batch, values)

		// Ejecutar batch cuando alcance el tamaño
		if len(batch) >= batchSize {
			if err := executeBatchInsert(ctx, localDialect, tx, schema, table, columns, batch); err != nil {
				log.Error(err, "Error en batch insert", "batchSize", len(batch))
				res.Error = err
				return res
			}
			rowCount += len(batch)
			log.V(2).Info("Batch insertado", "rows", len(batch), "totalRows", rowCount)
			batch = batch[:0] // Reset batch sin realocar
		}
	}

	// Insertar filas restantes
	if len(batch) > 0 {
		if err := executeBatchInsert(ctx, localDialect, tx, schema, table, columns, batch); err != nil {
			log.Error(err, "Error en batch insert final", "batchSize", len(batch))
			res.Error = err
			return res
		}
		rowCount += len(batch)
	}

	if err := rows.Err(); err != nil {
		log.Error(err, "Error iterando filas")
		res.Error = fmt.Errorf("error iterando filas: %w", err)
		return res
	}

	// Commit transacción
	if err := tx.Commit(); err != nil {
		log.Error(err, "Error en commit")
		res.Error = fmt.Errorf("error en commit: %w", err)
		return res
	}

	res.Value.RowCount = rowCount
	log.Info("Tabla sincronizada", "rows", rowCount, "duration_ms", time.Since(start).Milliseconds())
	return res
}

// executeBatchInsert ejecuta un batch insert optimizado
func executeBatchInsert(ctx context.Context, d db.Dialect, tx *sql.Tx, schema, table string, columns []string, batch [][]interface{}) error {
	if len(batch) == 0 {
		return nil
	}

	quotedColumns := make([]string, len(columns))
	for i, col := range columns {
		quotedColumns[i] = d.QuoteIdentifier(col)
	}

	// Construir query con múltiples VALUES
	var sb strings.Builder
	sb.WriteString("INSERT INTO ")
	sb.WriteString(d.QuoteIdentifier(schema))
	sb.WriteString(".")
	sb.WriteString(d.QuoteIdentifier(table))
	sb.WriteString(" (")
	sb.WriteString(strings.Join(quotedColumns, ", "))
	sb.WriteString(") VALUES ")

	paramCount := 1
	allValues := make([]interface{}, 0, len(batch)*len(columns))

	for i, row := range batch {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("(")
		for j := range columns {
			if j > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(d.Placeholder(paramCount))
			paramCount++
			allValues = append(allValues, row[j])
		}
		sb.WriteString(")")
	}

	sb.WriteString(d.OnConflictSuffix())

	_, err := tx.ExecContext(ctx, sb.String(), allValues...)
	return err
}

// TableTask representa una tarea de sincronización
type TableTask struct {
	Schema string
	Table  string
	Filter string
}

// SyncTablesParallel sincroniza múltiples tablas en paralelo usando un pool genérico.
func SyncTablesParallel(ctx context.Context, remoteDialect, localDialect db.Dialect, remoteDB, localDB *sql.DB, tasks []TableTask, numWorkers, batchSize int) []Result[TableSyncInfo] {
	return ProcessParallel(ctx, tasks, numWorkers, func(task TableTask) Result[TableSyncInfo] {
		return SyncTableOptimized(ctx, remoteDialect, localDialect, remoteDB, localDB, task.Schema, task.Table, task.Filter, batchSize)
	})
}

// ProcessParallel es un worker pool genérico que procesa items de tipo T y devuelve resultados de tipo R.
func ProcessParallel[T, R any](ctx context.Context, items []T, numWorkers int, fn func(T) R) []R {
	if len(items) == 0 {
		return nil
	}

	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	if numWorkers > len(items) {
		numWorkers = len(items)
	}

	taskChan := make(chan T)
	resultChan := make(chan R, len(items))
	var wg sync.WaitGroup

	// Iniciar workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range taskChan {
				select {
				case resultChan <- fn(item):
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	// Enviar items
	go func() {
		defer close(taskChan)
		for _, item := range items {
			select {
			case taskChan <- item:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Esperar y cerrar resultChan
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Recolectar resultados
	results := make([]R, 0, len(items))
	for {
		select {
		case r, ok := <-resultChan:
			if !ok {
				return results
			}
			results = append(results, r)
		case <-ctx.Done():
			// Retornar resultados parciales si el contexto se cancela
			return results
		}
	}
}
