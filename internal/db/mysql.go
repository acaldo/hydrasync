package db

import (
	"fmt"
)

// MySQLDialect implementa la interfaz para MySQL.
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
	// En MySQL 'schema' suele ser el nombre de la BD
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
	// MySQL usa INSERT IGNORE o ON DUPLICATE KEY UPDATE.
	// Para hacerlo similar a DO NOTHING, INSERT IGNORE es preferible, 
	// pero OnConflictSuffix se concatena al final del query construido.
	// INSERT IGNORE se pone al principio. Para mantener la estructura build query:
	return " ON DUPLICATE KEY UPDATE id=id" // Hack común si hay PK numérica
}

func (d MySQLDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf("`%s`", name)
}
