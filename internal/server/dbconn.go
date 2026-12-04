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
	dataSource := createLocalDBUrl(conn)
	if dbURL, ok := os.LookupEnv("DATABASE_URL"); ok {
		dataSource = dbURL
	}
	return sql.Open(Driver, dataSource)
}

func createLocalDBUrl(conn LocalDBConnection) string {
	return fmt.Sprintf("user=%s dbname=%s sslmode=disable", conn.User, conn.DBName)
}
