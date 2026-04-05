package db

import (
	"fmt"
)

// MySQLDialect implements the interface for MySQL.
type MySQLDialect struct{}

func (d MySQLDialect) Name() string       { return "mysql" }
func (d MySQLDialect) DriverName() string { return "mysql" }

func (d MySQLDialect) GetDSN(c ConnectionConfig) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		c.User, c.Password, c.Host, c.Port, c.DBName,
	)
}

func (d MySQLDialect) GetTablesQuery(schema string) (string, []any) {
	// In MySQL, 'schema' is usually the DB name
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = ? 
		AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`
	return query, []any{schema}
}

func (d MySQLDialect) Placeholder(i int) string {
	return "?"
}

func (d MySQLDialect) OnConflictSuffix() string {
	// MySQL uses INSERT IGNORE or ON DUPLICATE KEY UPDATE.
	// To make it similar to DO NOTHING, INSERT IGNORE is preferable, 
	// but OnConflictSuffix is concatenated at the end of the built query.
	// INSERT IGNORE is placed at the beginning. To keep the query building structure:
	return " ON DUPLICATE KEY UPDATE id=id" // Common hack if there is a numeric PK
}

func (d MySQLDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf("`%s`", name)
}
