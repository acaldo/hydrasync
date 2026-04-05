package service

import (
	"context"
	"fmt"

	"hydrasync/internal/config"
	"hydrasync/internal/db"
	"hydrasync/internal/logger"
	"hydrasync/internal/repository"
)

// SyncService implements the synchronization logic.
type SyncService struct {
	dbManager db.DBManager
	cfg       *config.Config
}

// NewSyncService creates a new instance of SyncService.
func NewSyncService(dbManager db.DBManager, cfg *config.Config) *SyncService {
	return &SyncService{
		dbManager: dbManager,
		cfg:       cfg,
	}
}

// Sync executes the synchronization of a schema based on the YAML configuration.
func (s *SyncService) Sync(ctx context.Context, schema string, tableName string) (string, error) {
	log := logger.WithName("sync").WithValues("schema", schema)
	if tableName != "" {
		log = log.WithValues("table", tableName)
	}

	// Get schema configuration
	schemaConfig, ok := s.cfg.GetSchemaConfig(schema)
	if !ok {
		err := fmt.Errorf("schema '%s' not configured in config.yml", schema)
		log.Error(err, "Schema not found")
		return "", err
	}

	// Verify connections
	if err := s.dbManager.Remote().PingContext(ctx); err != nil {
		log.Error(err, "Could not connect to remote DB")
		return "", fmt.Errorf("could not connect to remote DB: %w", err)
	}
	if err := s.dbManager.Local().PingContext(ctx); err != nil {
		log.Error(err, "Could not connect to local DB")
		return "", fmt.Errorf("could not connect to local DB: %w", err)
	}

	log.Info("Connections verified")

	// Get table list from schema
	tables, err := repository.GetSchemaTables(ctx, s.dbManager.RemoteDialect(), s.dbManager.Remote(), schema)
	if err != nil {
		log.Error(err, "Error retrieving tables")
		return "", fmt.Errorf("error retrieving tables: %w", err)
	}

	// If a table was specified, filter the list
	if tableName != "" {
		found := false
		for _, t := range tables {
			if t == tableName {
				found = true
				break
			}
		}
		if !found {
			err := fmt.Errorf("table '%s' does not exist in schema '%s'", tableName, schema)
			log.Error(err, "Table not found")
			return "", err
		}
		tables = []string{tableName}
	}

	// Build synchronization tasks
	var tasks []repository.TableTask
	var skippedTables []string

	for _, table := range tables {
		// Check if table is excluded
		if schemaConfig.IsTableExcluded(table) {
			skippedTables = append(skippedTables, table)
			log.V(1).Info("Table skipped", "table", table)
			continue
		}

		tasks = append(tasks, repository.TableTask{
			Schema: schema,
			Table:  table,
			Filter: schemaConfig.GetTableFilter(table),
		})
	}

	log.Info("Starting synchronization", "tables", len(tasks), "skipped", len(skippedTables))

	// Synchronize in parallel with workers using dialects
	results := repository.SyncTablesParallel(ctx, s.dbManager.RemoteDialect(), s.dbManager.LocalDialect(), s.dbManager.Remote(), s.dbManager.Local(), tasks, 0, s.cfg.GetBatchSize())

	// Process results
	var syncedCount, errorCount, totalRows int
	var errors []string

	for _, r := range results {
		if r.Error != nil {
			errorCount++
			errors = append(errors, fmt.Sprintf("%s: %v", r.Value.Table, r.Error))
			log.Error(r.Error, "Error in table", "table", r.Value.Table)
		} else {
			syncedCount++
			totalRows += r.Value.RowCount
		}
	}

	result := fmt.Sprintf("Synchronized: %d tables (%d rows), Skipped: %d, Errors: %d",
		syncedCount, totalRows, len(skippedTables), errorCount)

	if errorCount > 0 {
		log.Error(fmt.Errorf("%d errors", errorCount), "Synchronization completed with errors", "errors", errors)
		return result, fmt.Errorf("errors: %v", errors)
	}

	log.Info("Synchronization completed", "tables", syncedCount, "rows", totalRows)
	return result, nil
}
