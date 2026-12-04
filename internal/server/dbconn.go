// Package server holds shared helpers: Postgres connection, JSONB column type
// and JSON message responses.
package server

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

// LocalDBConnection describes the local Postgres database used when
// DATABASE_URL is not set.
type LocalDBConnection struct {
	User   string
	DBName string
}

// Driver is the database/sql driver name.
const Driver = "postgres"

// CreateDBConnection opens a Postgres connection. DATABASE_URL (set on Heroku)
// takes precedence over the local connection settings.
func CreateDBConnection(conn LocalDBConnection) (*sql.DB, error) {
	return sql.Open(Driver, dataSourceName(conn))
}

func dataSourceName(conn LocalDBConnection) string {
	if dbURL, ok := os.LookupEnv("DATABASE_URL"); ok {
		return dbURL
	}
	return createLocalDBUrl(conn)
}

func createLocalDBUrl(conn LocalDBConnection) string {
	return fmt.Sprintf("user=%s dbname=%s sslmode=disable", conn.User, conn.DBName)
}
