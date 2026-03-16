package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"db-sync/internal/config"
)

// Syncer define la interfaz para el servicio de sincronización.
type Syncer interface {
	Sync(ctx context.Context, schema string, table string) (string, error)
}

// ConfigProvider define la interfaz para obtener configuración.
type ConfigProvider interface {
	GetSchemaConfig(schema string) (config.SchemaConfig, bool)
	GetAvailableSchemas() []string
}

// SchemaHandler maneja las peticiones HTTP para sincronización de schemas.
type SchemaHandler struct {
	syncer Syncer
	cfg    ConfigProvider
}

// Response es una estructura genérica para respuestas de API.
type Response[T any] struct {
	Status   string `json:"status"`
	Data     T      `json:"data,omitempty"`
	Message  string `json:"message,omitempty"`
	Duration string `json:"duration,omitempty"`
	Error    string `json:"error,omitempty"`
}

// NewSchemaHandler crea una nueva instancia de SchemaHandler usando interfaces.
func NewSchemaHandler(syncer Syncer, cfg ConfigProvider) *SchemaHandler {
	return &SchemaHandler{
		syncer: syncer,
		cfg:    cfg,
	}
}

func (h *SchemaHandler) SyncHandler(w http.ResponseWriter, r *http.Request) {
	schema := r.PathValue("schema")
	table := r.PathValue("table")

	w.Header().Set("Content-Type", "application/json")

	// Validar que el schema esté configurado
	if _, ok := h.cfg.GetSchemaConfig(schema); !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response[any]{
			Status: "error",
			Error:  "schema no configurado. Schemas disponibles: " + strings.Join(h.cfg.GetAvailableSchemas(), ", "),
		})
		return
	}

	// Medir tiempo de ejecución
	start := time.Now()

	// Ejecutar sincronización
	result, err := h.syncer.Sync(r.Context(), schema, table)

	// Calcular duración
	duration := time.Since(start)
	durationStr := formatDuration(duration)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response[string]{
			Status:   "error",
			Data:     schema,
			Message:  result,
			Duration: durationStr,
			Error:    err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response[string]{
		Status:   "success",
		Data:     schema,
		Message:  result,
		Duration: durationStr,
	})
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(time.Second).String()
}
