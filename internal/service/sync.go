package service

import (
	"context"
	"fmt"

	"db-sync/internal/config"
	"db-sync/internal/db"
	"db-sync/internal/logger"
	"db-sync/internal/repository"
)

// SyncService implementa la lógica de sincronización.
type SyncService struct {
	dbManager db.DBManager
	cfg       *config.Config
}

// NewSyncService crea una nueva instancia de SyncService.
func NewSyncService(dbManager db.DBManager, cfg *config.Config) *SyncService {
	return &SyncService{
		dbManager: dbManager,
		cfg:       cfg,
	}
}

// Sync ejecuta la sincronización de un schema basándose en la configuración YAML.
func (s *SyncService) Sync(ctx context.Context, schema string, tableName string) (string, error) {
	log := logger.WithName("sync").WithValues("schema", schema)
	if tableName != "" {
		log = log.WithValues("table", tableName)
	}

	// Obtener configuración del schema
	schemaConfig, ok := s.cfg.GetSchemaConfig(schema)
	if !ok {
		err := fmt.Errorf("schema '%s' no configurado en config.yml", schema)
		log.Error(err, "Schema no encontrado")
		return "", err
	}

	// Verificar conexiones
	if err := s.dbManager.Remote().PingContext(ctx); err != nil {
		log.Error(err, "No se pudo conectar a BD remota")
		return "", fmt.Errorf("no se pudo conectar a BD remota: %w", err)
	}
	if err := s.dbManager.Local().PingContext(ctx); err != nil {
		log.Error(err, "No se pudo conectar a BD local")
		return "", fmt.Errorf("no se pudo conectar a BD local: %w", err)
	}

	log.Info("Conexiones verificadas")

	// Obtener lista de tablas del schema
	tables, err := repository.GetSchemaTables(ctx, s.dbManager.RemoteDialect(), s.dbManager.Remote(), schema)
	if err != nil {
		log.Error(err, "Error obteniendo tablas")
		return "", fmt.Errorf("error obteniendo tablas: %w", err)
	}

	// Si se especificó una tabla, filtrar la lista
	if tableName != "" {
		found := false
		for _, t := range tables {
			if t == tableName {
				found = true
				break
			}
		}
		if !found {
			err := fmt.Errorf("la tabla '%s' no existe en el schema '%s'", tableName, schema)
			log.Error(err, "Tabla no encontrada")
			return "", err
		}
		tables = []string{tableName}
	}

	// Construir tareas de sincronización
	var tasks []repository.TableTask
	var skippedTables []string

	for _, table := range tables {
		// Verificar si la tabla está excluida
		if schemaConfig.IsTableExcluded(table) {
			skippedTables = append(skippedTables, table)
			log.V(1).Info("Tabla ignorada", "table", table)
			continue
		}

		tasks = append(tasks, repository.TableTask{
			Schema: schema,
			Table:  table,
			Filter: schemaConfig.GetTableFilter(table),
		})
	}

	log.Info("Iniciando sincronización", "tablas", len(tasks), "ignoradas", len(skippedTables))

	// Sincronizar en paralelo con workers usando dialectos
	results := repository.SyncTablesParallel(ctx, s.dbManager.RemoteDialect(), s.dbManager.LocalDialect(), s.dbManager.Remote(), s.dbManager.Local(), tasks, 0, s.cfg.GetBatchSize())

	// Procesar resultados
	var syncedCount, errorCount, totalRows int
	var errors []string

	for _, r := range results {
		if r.Error != nil {
			errorCount++
			errors = append(errors, fmt.Sprintf("%s: %v", r.Value.Table, r.Error))
			log.Error(r.Error, "Error en tabla", "table", r.Value.Table)
		} else {
			syncedCount++
			totalRows += r.Value.RowCount
		}
	}

	result := fmt.Sprintf("Sincronizadas: %d tablas (%d filas), Ignoradas: %d, Errores: %d",
		syncedCount, totalRows, len(skippedTables), errorCount)

	if errorCount > 0 {
		log.Error(fmt.Errorf("%d errores", errorCount), "Sincronización con errores", "errors", errors)
		return result, fmt.Errorf("errores: %v", errors)
	}

	log.Info("Sincronización completada", "tablas", syncedCount, "filas", totalRows)
	return result, nil
}
