package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"db-sync/config"
	"db-sync/db"
	"db-sync/services"
)

type SchemaHandler struct {
	DB *db.DBManager
}

type Response struct {
	Status   string `json:"status"`
	Schema   string `json:"schema,omitempty"`
	Message  string `json:"message,omitempty"`
	Duration string `json:"duration,omitempty"`
	Error    string `json:"error,omitempty"`
}

func NewSchemaHandler(dbManager *db.DBManager) *SchemaHandler {
	return &SchemaHandler{DB: dbManager}
}

func (h *SchemaHandler) SyncHandler(w http.ResponseWriter, r *http.Request) {
	schema := r.PathValue("schema")

	w.Header().Set("Content-Type", "application/json")

	// Validar que el schema esté configurado
	if _, ok := config.GetSchemaConfig(schema); !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "schema no configurado. Schemas disponibles: " + formatSchemas(),
		})
		return
	}

	// Medir tiempo de ejecución
	start := time.Now()

	// Ejecutar sincronización
	result, err := services.Sync(r.Context(), h.DB, schema)

	// Calcular duración
	duration := time.Since(start)
	durationStr := formatDuration(duration)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{
			Status:   "error",
			Schema:   schema,
			Message:  result,
			Duration: durationStr,
			Error:    err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:   "success",
		Schema:   schema,
		Message:  result,
		Duration: durationStr,
	})
}

func formatSchemas() string {
	schemas := config.GetAvailableSchemas()
	result := ""
	for i, s := range schemas {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	if d < time.Minute {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(time.Second).String()
}
