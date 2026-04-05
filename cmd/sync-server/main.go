package main

import (
	"fmt"
	"net/http"
	"os"

	"hydrasync/internal/api"
	"hydrasync/internal/config"
	"hydrasync/internal/db"
	"hydrasync/internal/logger"
	"hydrasync/internal/service"
)

func main() {
	// Initialize logger (verbosity: 0=info, 1=debug, 2=trace)
	logger.Init(1)
	log := logger.WithName("main")

	// Load configuration
	appCfg, err := config.Load("config.yml")
	if err != nil {
		log.Error(err, "Error loading configuration")
		os.Exit(1)
	}
	log.Info("Configuration loaded", "schemas", appCfg.GetAvailableSchemas())

	// Initialize DB connections
	remoteType := os.Getenv("REMOTE_DB_TYPE")
	if remoteType == "" {
		remoteType = "postgres" // default
	}
	localType := os.Getenv("LOCAL_DB_TYPE")
	if localType == "" {
		localType = "postgres" // default
	}

	// Validate supported engines
	if !appCfg.IsEngineSupported(remoteType) {
		log.Error(fmt.Errorf("remote engine '%s' not supported", remoteType), "Limited support", "supported", appCfg.Engines)
		os.Exit(1)
	}
	if !appCfg.IsEngineSupported(localType) {
		log.Error(fmt.Errorf("local engine '%s' not supported", localType), "Limited support", "supported", appCfg.Engines)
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
		log.Error(err, "Error initializing connections")
		os.Exit(1)
	}
	defer dbManager.Close()

	log.Info("DB connections initialized")

	// Create service
	syncService := service.NewSyncService(dbManager, appCfg)

	// Create handler
	schemaHandler := api.NewSchemaHandler(syncService, appCfg)

	// Configure routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sync/{schema}", schemaHandler.SyncHandler)
	mux.HandleFunc("GET /sync/{schema}/{table}", schemaHandler.SyncHandler)

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Start server
	port := ":8081"
	log.Info("Server started",
		"port", port,
		"endpoints", []string{"/sync/{schema}", "/health"},
	)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Error(err, "Error starting server")
		os.Exit(1)
	}
}
