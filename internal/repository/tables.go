package repository

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"hydrasync/internal/db"
	"hydrasync/internal/logger"
)

const (
	// Number of parallel workers (based on available CPUs)
	DefaultWorkers = 0 // 0 = auto (runtime.NumCPU())
	// Worker channel buffer
	ChannelBuffer = 25
)

// GetSchemaTables retrieves all tables from a specific schema using the dialect
func GetSchemaTables(ctx context.Context, d db.Dialect, sqlDB *sql.DB, schema string) ([]string, error) {
	log := logger.WithName("utils").WithValues("schema", schema)

	query, args := d.GetTablesQuery(schema)

	rows, err := sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		log.Error(err, "Error retrieving tables")
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		if err := rows.Scan(&table); err != nil {
			log.Error(err, "Error scanning table")
			return nil, err
		}
		tables = append(tables, table)
	}

	log.V(1).Info("Tables retrieved", "count", len(tables))
	return tables, rows.Err()
}

// Result is a generic structure to represent the result of an operation that can fail.
type Result[T any] struct {
	Value T
	Error error
}

// TableSyncInfo contains information about the synchronization result of a table.
type TableSyncInfo struct {
	Table    string
	RowCount int
}

// SyncTableOptimized synchronizes a table with performance optimizations
func SyncTableOptimized(ctx context.Context, remoteDialect, localDialect db.Dialect, remoteDB, localDB *sql.DB, schema, table, filter string, batchSize int) Result[TableSyncInfo] {
	start := time.Now()
	log := logger.WithName("sync").WithValues("schema", schema, "table", table)
	res := Result[TableSyncInfo]{Value: TableSyncInfo{Table: table}}

	remoteTable := remoteDialect.QuoteIdentifier(schema) + "." + remoteDialect.QuoteIdentifier(table)
	localTable := localDialect.QuoteIdentifier(schema) + "." + localDialect.QuoteIdentifier(table)

	// Build query with filter if applicable
	query := fmt.Sprintf("SELECT * FROM %s", remoteTable)
	if filter != "" {
		query = fmt.Sprintf("%s %s", query, filter)
		log.V(1).Info("Applying filter", "filter", filter)
	}

	// Get data from remote DB
	rows, err := remoteDB.QueryContext(ctx, query)
	if err != nil {
		log.Error(err, "Error reading data from remote DB")
		res.Error = fmt.Errorf("error reading data: %w", err)
		return res
	}
	defer rows.Close()

	// Get columns
	columns, err := rows.Columns()
	if err != nil {
		log.Error(err, "Error obtaining columns")
		res.Error = fmt.Errorf("error obtaining columns: %w", err)
		return res
	}

	if len(columns) == 0 {
		log.V(1).Info("Table without columns, ignoring")
		return res
	}

	// Start transaction in local DB
	tx, err := localDB.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err, "Error starting transaction")
		res.Error = fmt.Errorf("error starting transaction: %w", err)
		return res
	}
	defer tx.Rollback()

	// Clean local table before inserting
	if filter == "" {
		_, err = tx.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", localTable))
		if err != nil {
			log.Error(err, "Error cleaning table")
			res.Error = fmt.Errorf("error cleaning table: %w", err)
			return res
		}
		log.V(1).Info("Table cleaned")
	}

	// Prepare batch insert
	rowCount := 0
	batch := make([][]interface{}, 0, batchSize)

	for rows.Next() {
		// Prepare to scan values dynamically
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			log.Error(err, "Error scanning row")
			res.Error = fmt.Errorf("error scanning row: %w", err)
			return res
		}

		batch = append(batch, values)

		// Execute batch when it reaches the size
		if len(batch) >= batchSize {
			if err := executeBatchInsert(ctx, localDialect, tx, schema, table, columns, batch); err != nil {
				log.Error(err, "Error in batch insert", "batchSize", len(batch))
				res.Error = err
				return res
			}
			rowCount += len(batch)
			log.V(2).Info("Batch inserted", "rows", len(batch), "totalRows", rowCount)
			batch = batch[:0] // Reset batch without reallocating
		}
	}

	// Insert remaining rows
	if len(batch) > 0 {
		if err := executeBatchInsert(ctx, localDialect, tx, schema, table, columns, batch); err != nil {
			log.Error(err, "Error in final batch insert", "batchSize", len(batch))
			res.Error = err
			return res
		}
		rowCount += len(batch)
	}

	if err := rows.Err(); err != nil {
		log.Error(err, "Error iterating rows")
		res.Error = fmt.Errorf("error iterating rows: %w", err)
		return res
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Error(err, "Error in commit")
		res.Error = fmt.Errorf("error in commit: %w", err)
		return res
	}

	res.Value.RowCount = rowCount
	log.Info("Table synchronized", "rows", rowCount, "duration_ms", time.Since(start).Milliseconds())
	return res
}

// executeBatchInsert executes an optimized batch insert
func executeBatchInsert(ctx context.Context, d db.Dialect, tx *sql.Tx, schema, table string, columns []string, batch [][]interface{}) error {
	if len(batch) == 0 {
		return nil
	}

	quotedColumns := make([]string, len(columns))
	for i, col := range columns {
		quotedColumns[i] = d.QuoteIdentifier(col)
	}

	// Build query with multiple VALUES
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

// TableTask represents a synchronization task
type TableTask struct {
	Schema string
	Table  string
	Filter string
}

// SyncTablesParallel synchronizes multiple tables in parallel using a generic pool.
func SyncTablesParallel(ctx context.Context, remoteDialect, localDialect db.Dialect, remoteDB, localDB *sql.DB, tasks []TableTask, numWorkers, batchSize int) []Result[TableSyncInfo] {
	return ProcessParallel(ctx, tasks, numWorkers, func(task TableTask) Result[TableSyncInfo] {
		return SyncTableOptimized(ctx, remoteDialect, localDialect, remoteDB, localDB, task.Schema, task.Table, task.Filter, batchSize)
	})
}

// ProcessParallel is a generic worker pool that processes items of type T and returns results of type R.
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

	// Start workers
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

	// Send items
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

	// Wait and close resultChan
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	results := make([]R, 0, len(items))
	for {
		select {
		case r, ok := <-resultChan:
			if !ok {
				return results
			}
			results = append(results, r)
		case <-ctx.Done():
			// Return partial results if the context is canceled
			return results
		}
	}
}
