package main

import (
	"fmt"
	"net/http"
	"os"

	"db-sync/internal/api"
	"db-sync/internal/config"
	"db-sync/internal/db"
	"db-sync/internal/logger"
	"db-sync/internal/service"
)

func main() {
	// Inicializar logger (verbosity: 0=info, 1=debug, 2=trace)
	logger.Init(1)
	log := logger.WithName("main")

	// Cargar configuración
	appCfg, err := config.Load("config.yml")
	if err != nil {
		log.Error(err, "Error cargando configuración")
		os.Exit(1)
	}
	log.Info("Configuración cargada", "schemas", appCfg.GetAvailableSchemas())

	// Inicializar conexiones a BD
	remoteType := os.Getenv("REMOTE_DB_TYPE")
	if remoteType == "" {
		remoteType = "postgres" // default
	}
	localType := os.Getenv("LOCAL_DB_TYPE")
	if localType == "" {
		localType = "postgres" // default
	}

	// Validar motores soportados
	if !appCfg.IsEngineSupported(remoteType) {
		log.Error(fmt.Errorf("motor remoto '%s' no soportado", remoteType), "Soporte limitado", "soportados", appCfg.Engines)
		os.Exit(1)
	}
	if !appCfg.IsEngineSupported(localType) {
		log.Error(fmt.Errorf("motor local '%s' no soportado", localType), "Soporte limitado", "soportados", appCfg.Engines)
		os.Exit(1)
	}

	dbCfg := db.Config{
		RemoteType:     remoteType,
		RemoteHost:     os.Getenv("REMOTE_DB_HOST"),
		RemotePort:     os.Getenv("REMOTE_DB_PORT"),
		RemoteUser:     os.Getenv("REMOTE_DB_USER"),
		RemotePassword: os.Getenv("REMOTE_DB_PASSWORD"),
		RemoteDBName:   os.Getenv("REMOTE_DB_NAME"),
		LocalType:      localType,
		LocalHost:      os.Getenv("LOCAL_DB_HOST"),
		LocalPort:      os.Getenv("LOCAL_DB_PORT"),
		LocalUser:      os.Getenv("LOCAL_DB_USER"),
		LocalPassword:  os.Getenv("LOCAL_DB_PASSWORD"),
		LocalDBName:    os.Getenv("LOCAL_DB_NAME"),
	}

	dbManager, err := db.NewDBManager(dbCfg)
	if err != nil {
		log.Error(err, "Error inicializando conexiones")
		os.Exit(1)
	}
	defer dbManager.Close()

	log.Info("Conexiones a BD inicializadas")

	// Crear servicio
	syncService := service.NewSyncService(dbManager, appCfg)

	// Crear handler
	schemaHandler := api.NewSchemaHandler(syncService, appCfg)

	// Configurar rutas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sync/{schema}", schemaHandler.SyncHandler)
	mux.HandleFunc("GET /sync/{schema}/{table}", schemaHandler.SyncHandler)

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Iniciar servidor
	port := ":8081"
	log.Info("Servidor iniciado",
		"port", port,
		"endpoints", []string{"/sync/{schema}", "/health"},
	)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Error(err, "Error iniciando servidor")
		os.Exit(1)
	}
}
