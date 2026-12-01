package dbconn

import (
	"testing"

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
