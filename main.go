package main

import (
	"net/http"

	"db-sync/config"
	"db-sync/db"
	"db-sync/handlers"
	"db-sync/logger"
)

func main() {
	// Inicializar logger (verbosity: 0=info, 1=debug, 2=trace)
	logger.Init(1)
	log := logger.WithName("main")

	// Cargar configuración
	if err := config.Load("config.yml"); err != nil {
		log.Error(err, "Error cargando configuración")
		panic(err)
	}
	log.Info("Configuración cargada", "schemas", config.GetAvailableSchemas())

	// Inicializar conexiones a BD
	dbManager, err := db.NewDBManager()
	if err != nil {
		log.Error(err, "Error inicializando conexiones")
		panic(err)
	}
	defer dbManager.Close()

	log.Info("Conexiones a BD inicializadas")

	// Crear handler
	schemaHandler := handlers.NewSchemaHandler(dbManager)

	// Configurar rutas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sync/{schema}", schemaHandler.SyncHandler)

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
		panic(err)
	}
}
