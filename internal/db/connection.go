package db

import (
	"database/sql"
	"fmt"

	"db-sync/internal/logger"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// DBManager define la interfaz para el manejo de bases de datos.
type DBManager interface {
	Remote() *sql.DB
	Local() *sql.DB
	RemoteDialect() Dialect
	LocalDialect() Dialect
	Close()
}

// dbManager implementa la interfaz DBManager.
type dbManager struct {
	remote        *sql.DB
	local         *sql.DB
	remoteDialect Dialect
	localDialect  Dialect
}

func (m *dbManager) Remote() *sql.DB      { return m.remote }
func (m *dbManager) Local() *sql.DB       { return m.local }
func (m *dbManager) RemoteDialect() Dialect { return m.remoteDialect }
func (m *dbManager) LocalDialect() Dialect  { return m.localDialect }

// Config contiene los parámetros de conexión para las bases de datos.
type Config struct {
	RemoteType     string
	RemoteHost     string
	RemotePort     string
	RemoteUser     string
	RemotePassword string
	RemoteDBName   string
	LocalType      string
	LocalHost      string
	LocalPort      string
	LocalUser      string
	LocalPassword  string
	LocalDBName    string
}

// NewDBManager crea una nueva instancia de DBManager con las conexiones inicializadas.
func NewDBManager(cfg Config) (DBManager, error) {
	log := logger.WithName("db")

	remoteDialect := GetDialect(cfg.RemoteType)
	localDialect := GetDialect(cfg.LocalType)

	remoteDSN := remoteDialect.GetDSN(ConnectionConfig{
		Host:     cfg.RemoteHost,
		Port:     cfg.RemotePort,
		User:     cfg.RemoteUser,
		Password: cfg.RemotePassword,
		DBName:   cfg.RemoteDBName,
	})

	localDSN := localDialect.GetDSN(ConnectionConfig{
		Host:     cfg.LocalHost,
		Port:     cfg.LocalPort,
		User:     cfg.LocalUser,
		Password: cfg.LocalPassword,
		DBName:   cfg.LocalDBName,
	})

	log.V(1).Info("Conectando a BD remota", "engine", remoteDialect.Name(), "host", cfg.RemoteHost)
	remoteDB, err := sql.Open(remoteDialect.DriverName(), remoteDSN)
	if err != nil {
		return nil, fmt.Errorf("error abriendo conexión remota (%s): %w", remoteDialect.Name(), err)
	}

	log.V(1).Info("Conectando a BD local", "engine", localDialect.Name(), "host", cfg.LocalHost)
	localDB, err := sql.Open(localDialect.DriverName(), localDSN)
	if err != nil {
		remoteDB.Close()
		return nil, fmt.Errorf("error abriendo conexión local (%s): %w", localDialect.Name(), err)
	}

	log.Info("Conexiones establecidas")

	return &dbManager{
		remote:        remoteDB,
		local:         localDB,
		remoteDialect: remoteDialect,
		localDialect:  localDialect,
	}, nil
}

func (m *dbManager) Close() {
	log := logger.WithName("db")
	if m.remote != nil {
		m.remote.Close()
	}
	if m.local != nil {
		m.local.Close()
	}
	log.Info("Conexiones cerradas")
}


