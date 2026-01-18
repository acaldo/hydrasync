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

	// Validar variables requeridas
	vars := []string{
		"REMOTE_DB_HOST", "REMOTE_DB_PORT", "REMOTE_DB_USER", "REMOTE_DB_PASSWORD", "REMOTE_DB_NAME",
		"LOCAL_DB_HOST", "LOCAL_DB_PORT", "LOCAL_DB_USER", "LOCAL_DB_PASSWORD", "LOCAL_DB_NAME",
	}

	for _, v := range vars {
		if os.Getenv(v) == "" {
			return nil, fmt.Errorf("variable de entorno requerida no encontrada: %s", v)
		}
	}

	remoteDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("REMOTE_DB_HOST"),
		os.Getenv("REMOTE_DB_PORT"),
		os.Getenv("REMOTE_DB_USER"),
		os.Getenv("REMOTE_DB_PASSWORD"),
		os.Getenv("REMOTE_DB_NAME"),
	)

	localDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("LOCAL_DB_HOST"),
		os.Getenv("LOCAL_DB_PORT"),
		os.Getenv("LOCAL_DB_USER"),
		os.Getenv("LOCAL_DB_PASSWORD"),
		os.Getenv("LOCAL_DB_NAME"),
	)

	log.V(1).Info("Conectando a BD remota", "host", os.Getenv("REMOTE_DB_HOST"), "db", os.Getenv("REMOTE_DB_NAME"))
	remoteDB, err := sql.Open("postgres", remoteDSN)
	if err != nil {
		log.Error(err, "Error abriendo conexión remota")
		return nil, fmt.Errorf("error abriendo conexión remota: %w", err)
	}

	log.V(1).Info("Conectando a BD local", "host", os.Getenv("LOCAL_DB_HOST"), "db", os.Getenv("LOCAL_DB_NAME"))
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


