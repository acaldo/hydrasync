package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// SchemaConfig individual schema configuration
type SchemaConfig struct {
	Excluded []string          `yaml:"excluded"`
	Filters  map[string]string `yaml:"filters"`
}

// Config complete application configuration
type Config struct {
	BatchSize int                     `yaml:"batch_size"`
	Engines   []string                `yaml:"engines"`
	Schemas   map[string]SchemaConfig `yaml:"schemas"`
}

const DefaultBatchSize = 1000

// GetBatchSize returns the configured batch size or the default
func (c *Config) GetBatchSize() int {
	if c == nil || c.BatchSize <= 0 {
		return DefaultBatchSize
	}
	return c.BatchSize
}

// IsEngineSupported verifies if a DB engine is supported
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

// Load loads the configuration from the YAML file and returns an instance
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading config: %w", err)
	}

	c := &Config{}
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("error parsing YAML: %w", err)
	}

	return c, nil
}

// GetSchemaConfig retrieves the configuration for a specific schema
func (c *Config) GetSchemaConfig(schema string) (SchemaConfig, bool) {
	if c == nil {
		return SchemaConfig{}, false
	}
	sc, ok := c.Schemas[schema]
	return sc, ok
}

// GetAvailableSchemas returns the configured schemas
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

// IsTableExcluded verifies if a table is excluded
func (sc SchemaConfig) IsTableExcluded(table string) bool {
	for _, t := range sc.Excluded {
		if t == table {
			return true
		}
	}
	return false
}

// GetTableFilter retrieves the filter for a table (empty if none)
func (sc SchemaConfig) GetTableFilter(table string) string {
	return sc.Filters[table]
}
