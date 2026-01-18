package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// SchemaConfig configuración de un schema individual
type SchemaConfig struct {
	Excluded []string          `yaml:"excluded"`
	Filters  map[string]string `yaml:"filters"`
}

// Config configuración completa de la aplicación
type Config struct {
	Schemas map[string]SchemaConfig `yaml:"schemas"`
}

var cfg *Config

// Load carga la configuración desde el archivo YAML
func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error leyendo config: %w", err)
	}

	cfg = &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("error parseando YAML: %w", err)
	}

	return nil
}

// GetSchemaConfig obtiene la configuración de un schema específico
func GetSchemaConfig(schema string) (SchemaConfig, bool) {
	if cfg == nil {
		return SchemaConfig{}, false
	}
	sc, ok := cfg.Schemas[schema]
	return sc, ok
}

// GetAvailableSchemas retorna los schemas configurados
func GetAvailableSchemas() []string {
	if cfg == nil {
		return nil
	}
	schemas := make([]string, 0, len(cfg.Schemas))
	for s := range cfg.Schemas {
		schemas = append(schemas, s)
	}
	return schemas
}

// IsTableExcluded verifica si una tabla está excluida
func (sc SchemaConfig) IsTableExcluded(table string) bool {
	for _, t := range sc.Excluded {
		if t == table {
			return true
		}
	}
	return false
}

// GetTableFilter obtiene el filtro para una tabla (vacío si no tiene)
func (sc SchemaConfig) GetTableFilter(table string) string {
	return sc.Filters[table]
}
