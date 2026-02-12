package db

// Dialect define las diferencias entre motores de base de datos.
type Dialect interface {
	Name() string
	DriverName() string
	GetDSN(cfg ConnectionConfig) string
	GetTablesQuery(schema string) (string, []any)
	Placeholder(i int) string
	OnConflictSuffix() string
	QuoteIdentifier(name string) string
}

// ConnectionConfig contiene los datos base para una conexión.
type ConnectionConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// GetDialect retorna el dialecto correspondiente al nombre.
func GetDialect(name string) Dialect {
	switch name {
	case "mysql":
		return MySQLDialect{}
	default:
		return PostgresDialect{}
	}
}
