package utils

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"db-sync/logger"
)

const (
	// Número de workers paralelos (basado en CPUs disponibles)
	DefaultWorkers = 0 // 0 = auto (runtime.NumCPU())
	// Tamaño del batch para inserts
	BatchSize = 1000
	// Buffer del canal de trabajo
	ChannelBuffer = 25
)

// GetSchemaTables obtiene todas las tablas de un schema específico
func GetSchemaTables(ctx context.Context, db *sql.DB, schema string) ([]string, error) {
	log := logger.WithName("utils").WithValues("schema", schema)

	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = $1 
		AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.QueryContext(ctx, query, schema)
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

// SyncResult resultado de sincronización de una tabla
type SyncResult struct {
	Table    string
	RowCount int
	Error    error
}

// SyncTableOptimized sincroniza una tabla con optimizaciones de performance
func SyncTableOptimized(ctx context.Context, remoteDB, localDB *sql.DB, schema, table, filter string) (int, error) {
	log := logger.WithName("sync").WithValues("schema", schema, "table", table)

	// Construir query con filtro si aplica
	query := fmt.Sprintf("SELECT * FROM %s.%s", schema, table)
	if filter != "" {
		query = fmt.Sprintf("%s %s", query, filter)
		log.V(1).Info("Aplicando filtro", "filter", filter)
	}

	// Obtener datos de BD remota
	rows, err := remoteDB.QueryContext(ctx, query)
	if err != nil {
		log.Error(err, "Error leyendo datos de BD remota")
		return 0, fmt.Errorf("error leyendo datos: %w", err)
	}
	defer rows.Close()

	// Obtener columnas
	columns, err := rows.Columns()
	if err != nil {
		log.Error(err, "Error obteniendo columnas")
		return 0, fmt.Errorf("error obteniendo columnas: %w", err)
	}

	if len(columns) == 0 {
		log.V(1).Info("Tabla sin columnas, ignorando")
		return 0, nil
	}

	// Iniciar transacción en BD local
	tx, err := localDB.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err, "Error iniciando transacción")
		return 0, fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer tx.Rollback()

	// Limpiar tabla local antes de insertar
	if filter == "" {
		_, err = tx.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s.%s", schema, table))
		if err != nil {
			log.Error(err, "Error limpiando tabla")
			return 0, fmt.Errorf("error limpiando tabla: %w", err)
		}
		log.V(1).Info("Tabla limpiada")
	}

	// Preparar batch insert
	rowCount := 0
	batch := make([][]interface{}, 0, BatchSize)

	for rows.Next() {
		// Preparar para escanear valores dinámicamente
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			log.Error(err, "Error escaneando fila")
			return 0, fmt.Errorf("error escaneando fila: %w", err)
		}

		batch = append(batch, values)

		// Ejecutar batch cuando alcance el tamaño
		if len(batch) >= BatchSize {
			if err := executeBatchInsert(ctx, tx, schema, table, columns, batch); err != nil {
				log.Error(err, "Error en batch insert", "batchSize", len(batch))
				return 0, err
			}
			rowCount += len(batch)
			log.V(2).Info("Batch insertado", "rows", len(batch), "totalRows", rowCount)
			batch = batch[:0] // Reset batch sin realocar
		}
	}

	// Insertar filas restantes
	if len(batch) > 0 {
		if err := executeBatchInsert(ctx, tx, schema, table, columns, batch); err != nil {
			log.Error(err, "Error en batch insert final", "batchSize", len(batch))
			return 0, err
		}
		rowCount += len(batch)
	}

	if err := rows.Err(); err != nil {
		log.Error(err, "Error iterando filas")
		return 0, fmt.Errorf("error iterando filas: %w", err)
	}

	// Commit transacción
	if err := tx.Commit(); err != nil {
		log.Error(err, "Error en commit")
		return 0, fmt.Errorf("error en commit: %w", err)
	}

	log.Info("Tabla sincronizada", "rows", rowCount)
	return rowCount, nil
}

// executeBatchInsert ejecuta un batch insert optimizado
func executeBatchInsert(ctx context.Context, tx *sql.Tx, schema, table string, columns []string, batch [][]interface{}) error {
	if len(batch) == 0 {
		return nil
	}

	// Construir query con múltiples VALUES
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("INSERT INTO %s.%s (%s) VALUES ", schema, table, strings.Join(columns, ", ")))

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
			sb.WriteString(fmt.Sprintf("$%d", paramCount))
			paramCount++
			allValues = append(allValues, row[j])
		}
		sb.WriteString(")")
	}

	sb.WriteString(" ON CONFLICT DO NOTHING")

	_, err := tx.ExecContext(ctx, sb.String(), allValues...)
	return err
}

// TableTask representa una tarea de sincronización
type TableTask struct {
	Schema string
	Table  string
	Filter string
}

// SyncTablesParallel sincroniza múltiples tablas en paralelo usando workers
func SyncTablesParallel(ctx context.Context, remoteDB, localDB *sql.DB, tasks []TableTask, numWorkers int) []SyncResult {
	log := logger.WithName("parallel")

	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	// Limitar workers al número de tareas
	if numWorkers > len(tasks) {
		numWorkers = len(tasks)
	}

	log.Info("Iniciando sincronización paralela", "workers", numWorkers, "tasks", len(tasks))

	taskChan := make(chan TableTask, ChannelBuffer)
	resultChan := make(chan SyncResult, len(tasks))
	var wg sync.WaitGroup

	// Iniciar workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			workerLog := log.WithValues("worker", workerID)

			for task := range taskChan {
				count, err := SyncTableOptimized(ctx, remoteDB, localDB, task.Schema, task.Table, task.Filter)
				resultChan <- SyncResult{
					Table:    task.Table,
					RowCount: count,
					Error:    err,
				}
				if err != nil {
					workerLog.Error(err, "Error sincronizando tabla", "table", task.Table)
				} else {
					workerLog.V(1).Info("Tabla completada", "table", task.Table, "rows", count)
				}
			}
		}(i)
	}

	// Enviar tareas
	go func() {
		for _, task := range tasks {
			taskChan <- task
		}
		close(taskChan)
	}()

	// Esperar a que terminen los workers
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Recolectar resultados
	results := make([]SyncResult, 0, len(tasks))
	for result := range resultChan {
		results = append(results, result)
	}

	log.Info("Sincronización paralela completada", "results", len(results))
	return results
}
