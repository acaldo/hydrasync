package db

import (
	"database/sql"
	"fmt"
	"os"

	"db-sync/logger"

	_ "github.com/lib/pq"
)

type DBManager struct {
	Remote *sql.DB
	Local  *sql.DB
}

func NewDBManager() (*DBManager, error) {
	log := logger.WithName("db")

	remoteDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("REMOTE_DB_HOST", "db"),
		getEnv("REMOTE_DB_PORT", "5432"),
		getEnv("REMOTE_DB_USER", "myuser"),
		getEnv("REMOTE_DB_PASSWORD", "mypassword"),
		getEnv("REMOTE_DB_NAME", "mydb2"),
	)

	localDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("LOCAL_DB_HOST", "db"),
		getEnv("LOCAL_DB_PORT", "5432"),
		getEnv("LOCAL_DB_USER", "myuser"),
		getEnv("LOCAL_DB_PASSWORD", "mypassword"),
		getEnv("LOCAL_DB_NAME", "mydb"),
	)

	log.V(1).Info("Conectando a BD remota", "host", getEnv("REMOTE_DB_HOST", "db"), "db", getEnv("REMOTE_DB_NAME", "mydb2"))
	remoteDB, err := sql.Open("postgres", remoteDSN)
	if err != nil {
		log.Error(err, "Error abriendo conexión remota")
		return nil, fmt.Errorf("error abriendo conexión remota: %w", err)
	}

	log.V(1).Info("Conectando a BD local", "host", getEnv("LOCAL_DB_HOST", "db"), "db", getEnv("LOCAL_DB_NAME", "mydb"))
	localDB, err := sql.Open("postgres", localDSN)
	if err != nil {
		remoteDB.Close()
		log.Error(err, "Error abriendo conexión local")
		return nil, fmt.Errorf("error abriendo conexión local: %w", err)
	}

	log.Info("Conexiones establecidas")

	return &DBManager{
		Remote: remoteDB,
		Local:  localDB,
	}, nil
}

func (m *DBManager) Close() {
	log := logger.WithName("db")
	if m.Remote != nil {
		m.Remote.Close()
	}
	if m.Local != nil {
		m.Local.Close()
	}
	log.Info("Conexiones cerradas")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
