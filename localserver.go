package main

// Helpers inlined from github.com/johnamadeo/server (no license published).

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

const dbDriver = "postgres"

// DBConnection : Parameters for connecting to a local Postgres database
type DBConnection struct {
	User   string
	DBName string
}

// CreateDBConnection : Open a DB handle using DATABASE_URL if set, else the local connection
func CreateDBConnection(conn DBConnection) (*sql.DB, error) {
	var dataSource string

	// On Heroku, DATABASE_URL is set; see
	// https://devcenter.heroku.com/articles/heroku-postgresql#provisioning-heroku-postgres
	if dbURL, ok := os.LookupEnv("DATABASE_URL"); ok {
		dataSource = dbURL
	} else {
		dataSource = createLocalDBUrl(conn)
	}

	return sql.Open(dbDriver, dataSource)
}

func createLocalDBUrl(conn DBConnection) string {
	return fmt.Sprintf(
		"user=%s dbname=%s sslmode=disable",
		conn.User,
		conn.DBName,
	)
}

// JSONB : For inserting/retrieving JSONB types from a Postgres database
// Copied from https://github.com/jinzhu/gorm/issues/516#issuecomment-109055198
type JSONB []byte

// Value implements driver.Valuer
func (j JSONB) Value() (driver.Value, error) {
	if j.IsNull() {
		return nil, nil
	}
	return string(j), nil
}

// Scan implements sql.Scanner
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	s, ok := value.([]byte)
	if !ok {
		return errors.New("Scan source was not string")
	}
	// The byte slice passed in is re-used, so copy it
	*j = append((*j)[0:0], s...)
	return nil
}

// MarshalJSON returns j as the JSON encoding of j.
func (j JSONB) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

// UnmarshalJSON sets *j to a copy of data.
func (j *JSONB) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("JSONB: UnmarshalJSON on nil pointer")
	}
	*j = append((*j)[0:0], data...)
	return nil
}

// IsNull : Whether the value is empty or JSON null
func (j JSONB) IsNull() bool {
	return len(j) == 0 || string(j) == "null"
}

// Equals : Byte-wise equality
func (j JSONB) Equals(j1 JSONB) bool {
	return bytes.Equal([]byte(j), []byte(j1))
}

// Message : JSON body for simple responses
type Message struct {
	Message string
}

// StrToBytes : JSON-encode a message string
func StrToBytes(message string) []byte {
	b, _ := json.Marshal(Message{message})
	return b
}

// ErrToBytes : JSON-encode an error's message
func ErrToBytes(err error) []byte {
	b, _ := json.Marshal(Message{err.Error()})
	return b
}
