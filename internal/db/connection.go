package db

import (
	"database/sql"
	"fmt"

	"hydrasync/internal/logger"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// DBManager defines the interface for database handling.
type DBManager interface {
	Remote() *sql.DB
	Local() *sql.DB
	RemoteDialect() Dialect
	LocalDialect() Dialect
	Close()
}

// dbManager implements the DBManager interface.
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

// Config contains the connection parameters for the databases.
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

// NewDBManager creates a new instance of DBManager with initialized connections.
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

	log.V(1).Info("Connecting to remote DB", "engine", remoteDialect.Name(), "host", cfg.RemoteHost)
	remoteDB, err := sql.Open(remoteDialect.DriverName(), remoteDSN)
	if err != nil {
		return nil, fmt.Errorf("error opening remote connection (%s): %w", remoteDialect.Name(), err)
	}

	log.V(1).Info("Connecting to local DB", "engine", localDialect.Name(), "host", cfg.LocalHost)
	localDB, err := sql.Open(localDialect.DriverName(), localDSN)
	if err != nil {
		remoteDB.Close()
		return nil, fmt.Errorf("error opening local connection (%s): %w", localDialect.Name(), err)
	}

	log.Info("Connections established")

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
	log.Info("Connections closed")
}


