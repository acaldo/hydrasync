package config

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLoad(t *testing.T) {
	// Crear un archivo temporal para el test
	tmpFile := "test_config.yml"
	defer os.Remove(tmpFile)

	testCfg := Config{
		Schemas: map[string]SchemaConfig{
			"public": {
				Excluded: []string{"audit_logs"},
				Filters:  map[string]string{"users": "WHERE active = true"},
			},
		},
	}

	data, _ := yaml.Marshal(testCfg)
	os.WriteFile(tmpFile, data, 0644)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Error cargando config: %v", err)
	}

	if len(cfg.Schemas) != 1 {
		t.Errorf("Se esperaba 1 schema, se obtuvo %d", len(cfg.Schemas))
	}

	sc, ok := cfg.GetSchemaConfig("public")
	if !ok {
		t.Fatal("No se encontró el schema public")
	}

	if sc.IsTableExcluded("audit_logs") != true {
		t.Error("Se esperaba que audit_logs estuviera excluida")
	}

	if sc.GetTableFilter("users") != "WHERE active = true" {
		t.Errorf("Filtro incorrecto para users: %s", sc.GetTableFilter("users"))
	}
}

func TestGetAvailableSchemas(t *testing.T) {
	cfg := &Config{
		Schemas: map[string]SchemaConfig{
			"schema1": {},
			"schema2": {},
		},
	}

	schemas := cfg.GetAvailableSchemas()
	if len(schemas) != 2 {
		t.Errorf("Se esperaban 2 schemas, se obtuvieron %d", len(schemas))
	}

	found1, found2 := false, false
	for _, s := range schemas {
		if s == "schema1" {
			found1 = true
		}
		if s == "schema2" {
			found2 = true
		}
	}

	if !found1 || !found2 {
		t.Error("No se encontraron todos los schemas esperados")
	}
}

func TestIsEngineSupported(t *testing.T) {
	cfg := &Config{
		Engines: []string{"postgres", "mysql"},
	}

	tests := []struct {
		engine string
		want   bool
	}{
		{"postgres", true},
		{"mysql", true},
		{"sqlite", false},
		{"", false},
		{"oracle", false},
	}

	for _, tt := range tests {
		got := cfg.IsEngineSupported(tt.engine)
		if got != tt.want {
			t.Errorf("IsEngineSupported(%s) = %v; want %v", tt.engine, got, tt.want)
		}
	}
}
