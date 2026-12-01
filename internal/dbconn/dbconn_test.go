package dbconn

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func TestLocalDataSource(t *testing.T) {
	assert.Equal(t, "user=u dbname=d sslmode=disable", localDataSource(LocalConfig{User: "u", DBName: "d"}))
}

func TestDataSourcePrefersDatabaseURL(t *testing.T) {
	t.Setenv(URLEnvVar, "postgres://x:y@host/db")
	assert.Equal(t, "postgres://x:y@host/db", DataSource(LocalConfig{User: "u", DBName: "d"}))
}

func TestOpenReturnsLazyHandle(t *testing.T) {
	t.Setenv(URLEnvVar, "postgres://x:y@127.0.0.1:1/db")
	db, err := Open(LocalConfig{})
	assert.NoError(t, err)
	assert.NotNil(t, db)
	db.Close()
}

func TestIsDuplicateKey(t *testing.T) {
	assert.False(t, IsDuplicateKey(nil))
	assert.False(t, IsDuplicateKey(errors.New("boom")))
	assert.True(t, IsDuplicateKey(&pgconn.PgError{Code: UniqueViolationCode}))
	assert.True(t, IsDuplicateKey(fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "23505"})))
	assert.False(t, IsDuplicateKey(&pgconn.PgError{Code: "23503", Message: "other"}))
	assert.True(t, IsDuplicateKey(errors.New("ERROR: duplicate key value violates unique constraint \"x\"")))
}
