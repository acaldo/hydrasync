package db

import (
	"database/sql"
	"fmt"

	"db-sync/internal/logger"

	_ "github.com/lib/pq"
)

// DBManager define la interfaz para el manejo de bases de datos.
type DBManager interface {
	Remote() *sql.DB
	Local() *sql.DB
	Close()
}

// dbManager implementa la interfaz DBManager.
type dbManager struct {
	remote *sql.DB
	local  *sql.DB
}

func (m *dbManager) Remote() *sql.DB { return m.remote }
func (m *dbManager) Local() *sql.DB  { return m.local }

// Config contiene los parámetros de conexión para las bases de datos.
type Config struct {
	RemoteHost     string
	RemotePort     string
	RemoteUser     string
	RemotePassword string
	RemoteDBName   string
	LocalHost      string
	LocalPort      string
	LocalUser      string
	LocalPassword  string
	LocalDBName    string
}

// NewDBManager crea una nueva instancia de DBManager con las conexiones inicializadas.
func NewDBManager(cfg Config) (DBManager, error) {
	log := logger.WithName("db")

	remoteDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.RemoteHost, cfg.RemotePort, cfg.RemoteUser, cfg.RemotePassword, cfg.RemoteDBName,
	)

	localDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.LocalHost, cfg.LocalPort, cfg.LocalUser, cfg.LocalPassword, cfg.LocalDBName,
	)

	log.V(1).Info("Conectando a BD remota", "host", cfg.RemoteHost, "db", cfg.RemoteDBName)
	remoteDB, err := sql.Open("postgres", remoteDSN)
	if err != nil {
		return nil, fmt.Errorf("error abriendo conexión remota: %w", err)
	}

	log.V(1).Info("Conectando a BD local", "host", cfg.LocalHost, "db", cfg.LocalDBName)
	localDB, err := sql.Open("postgres", localDSN)
	if err != nil {
		remoteDB.Close()
		return nil, fmt.Errorf("error abriendo conexión local: %w", err)
	}

	log.Info("Conexiones establecidas")

	return &dbManager{
		remote: remoteDB,
		local:  localDB,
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


