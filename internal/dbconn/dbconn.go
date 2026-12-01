// Package dbconn opens connections to the Mealbot Postgres database.
// Reimplemented to replace the former github.com/johnamadeo/server helpers (its license was not verified, so no code was copied from it).
package dbconn

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

const (
	// Driver : Name of the database/sql driver used for Postgres
	Driver = "pgx"
	// URLEnvVar : Environment variable holding the full database URL; set by Heroku when deployed.
	// https://devcenter.heroku.com/articles/heroku-postgresql#provisioning-heroku-postgres
	URLEnvVar = "DATABASE_URL"

	// UniqueViolationCode : SQLSTATE reported by Postgres when a unique constraint is violated
	UniqueViolationCode = "23505"
	// DuplicateKeyMessage : Message text Postgres uses for unique constraint violations; used as a fallback match
	DuplicateKeyMessage = "duplicate key value violates unique constraint"
)

// LocalConfig : Settings for connecting to a local Postgres database, used when DATABASE_URL is not set
type LocalConfig struct {
	User   string
	DBName string
	// URL : Full database URL; when non-empty it takes precedence over the other fields and the environment
	URL string
}

// DataSource : Connection string to use; DATABASE_URL takes precedence over the local settings
func DataSource(local LocalConfig) string {
	if local.URL != "" {
		return local.URL
	}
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

// IsDuplicateKey : True if err is (or wraps) a Postgres unique constraint violation (SQLSTATE 23505).
// Errors that do not carry a Postgres error code fall back to matching the Postgres message text.
func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == UniqueViolationCode
	}
	return strings.Contains(err.Error(), DuplicateKeyMessage)
}
