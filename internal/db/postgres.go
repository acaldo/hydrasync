package db

import (
	"fmt"
)

// PostgresDialect implements the interface for PostgreSQL.
type PostgresDialect struct{}

func (d PostgresDialect) Name() string       { return "postgres" }
func (d PostgresDialect) DriverName() string { return "postgres" }

func (d PostgresDialect) GetDSN(c ConnectionConfig) string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.DBName,
	)
}

func (d PostgresDialect) GetTablesQuery(schema string) (string, []any) {
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = $1 
		AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`
	return query, []any{schema}
}

func (d PostgresDialect) Placeholder(i int) string {
	return fmt.Sprintf("$%d", i)
}

func (d PostgresDialect) OnConflictSuffix() string {
	return " ON CONFLICT DO NOTHING"
}

func (d PostgresDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf("\"%s\"", name)
}
