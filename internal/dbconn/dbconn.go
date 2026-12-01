// Package dbconn opens connections to the Mealbot Postgres database.
package dbconn

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq" // registers the "postgres" database/sql driver
)

const (
	// Driver : Name of the database/sql driver used for Postgres
	Driver = "postgres"
	// URLEnvVar : Environment variable holding the full database URL; set by Heroku when deployed.
	// https://devcenter.heroku.com/articles/heroku-postgresql#provisioning-heroku-postgres
	URLEnvVar = "DATABASE_URL"
)

// LocalConfig : Settings for connecting to a local Postgres database, used when DATABASE_URL is not set
type LocalConfig struct {
	User   string
	DBName string
}

// DataSource : Connection string to use; DATABASE_URL takes precedence over the local settings
func DataSource(local LocalConfig) string {
	if url, ok := os.LookupEnv(URLEnvVar); ok {
		return url
	}
	return localDataSource(local)
}

func localDataSource(local LocalConfig) string {
	return fmt.Sprintf("user=%s dbname=%s sslmode=disable", local.User, local.DBName)
}

// Open : Create a database handle. The returned *sql.DB is nil if an error is returned.
func Open(local LocalConfig) (*sql.DB, error) {
	return sql.Open(Driver, DataSource(local))
}
