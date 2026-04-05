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
	BatchSize int                     `yaml:"batch_size"`
	Engines   []string                `yaml:"engines"`
	Schemas   map[string]SchemaConfig `yaml:"schemas"`
}

const DefaultBatchSize = 1000

// GetBatchSize retorna el batch size configurado o el default
func (c *Config) GetBatchSize() int {
	if c == nil || c.BatchSize <= 0 {
		return DefaultBatchSize
	}
	return c.BatchSize
}

// IsEngineSupported verifica si un motor de BD está soportado
func (c *Config) IsEngineSupported(engine string) bool {
	if c == nil || engine == "" {
		return false
	}
	for _, e := range c.Engines {
		if e == engine {
			return true
		}
	}
	return false
}

// Load carga la configuración desde el archivo YAML y retorna una instancia
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error leyendo config: %w", err)
	}

	c := &Config{}
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("error parseando YAML: %w", err)
	}

	return c, nil
}

// GetSchemaConfig obtiene la configuración de un schema específico
func (c *Config) GetSchemaConfig(schema string) (SchemaConfig, bool) {
	if c == nil {
		return SchemaConfig{}, false
	}
	sc, ok := c.Schemas[schema]
	return sc, ok
}

// GetAvailableSchemas retorna los schemas configurados
func (c *Config) GetAvailableSchemas() []string {
	if c == nil {
		return nil
	}
	schemas := make([]string, 0, len(c.Schemas))
	for s := range c.Schemas {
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
