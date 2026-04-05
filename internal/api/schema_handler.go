package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"hydrasync/internal/config"
)

// Syncer defines the interface for the synchronization service.
type Syncer interface {
	Sync(ctx context.Context, schema string, table string) (string, error)
}

// ConfigProvider defines the interface for obtaining configuration.
type ConfigProvider interface {
	GetSchemaConfig(schema string) (config.SchemaConfig, bool)
	GetAvailableSchemas() []string
}

// SchemaHandler handles HTTP requests for schema synchronization.
type SchemaHandler struct {
	syncer Syncer
	cfg    ConfigProvider
}

// Response is a generic structure for API responses.
type Response[T any] struct {
	Status   string `json:"status"`
	Data     T      `json:"data,omitempty"`
	Message  string `json:"message,omitempty"`
	Duration string `json:"duration,omitempty"`
	Error    string `json:"error,omitempty"`
}

// NewSchemaHandler creates a new instance of SchemaHandler using interfaces.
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

	// Validate that the schema is configured
	if _, ok := h.cfg.GetSchemaConfig(schema); !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response[any]{
			Status: "error",
			Error:  "schema not configured. Available schemas: " + strings.Join(h.cfg.GetAvailableSchemas(), ", "),
		})
		return
	}

	// Measure execution time
	start := time.Now()

	// Execute synchronization
	result, err := h.syncer.Sync(r.Context(), schema, table)

	// Calculate duration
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
