package db

// Dialect defines the differences between database engines.
type Dialect interface {
	Name() string
	DriverName() string
	GetDSN(cfg ConnectionConfig) string
	GetTablesQuery(schema string) (string, []any)
	Placeholder(i int) string
	OnConflictSuffix() string
	QuoteIdentifier(name string) string
}

// ConnectionConfig contains the base data for a connection.
type ConnectionConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// GetDialect returns the dialect corresponding to the name.
func GetDialect(name string) Dialect {
	switch name {
	case "mysql":
		return MySQLDialect{}
	default:
		return PostgresDialect{}
	}
}
