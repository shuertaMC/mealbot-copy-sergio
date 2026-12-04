package server

import (
	"bytes"
	"database/sql/driver"
	"errors"
)

// JSONB is a raw JSON value stored in a Postgres JSONB column.
type JSONB []byte

// Value implements driver.Valuer.
func (j JSONB) Value() (driver.Value, error) {
	if j.IsNull() {
		return nil, nil
	}
	return string(j), nil
}

// Scan implements sql.Scanner.
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	s, ok := value.([]byte)
	if !ok {
		return errors.New("Scan source was not []byte")
	}
	// The driver reuses the slice, so copy it.
	*j = append((*j)[0:0], s...)
	return nil
}

// MarshalJSON returns j as its own JSON encoding.
func (j JSONB) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

// UnmarshalJSON sets *j to a copy of data.
func (j *JSONB) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("server.JSONB: UnmarshalJSON on nil pointer")
	}
	*j = append((*j)[0:0], data...)
	return nil
}

// IsNull reports whether j is empty or the JSON null literal.
func (j JSONB) IsNull() bool {
	return len(j) == 0 || string(j) == "null"
}

// Equals reports whether two values hold identical bytes.
func (j JSONB) Equals(other JSONB) bool {
	return bytes.Equal(j, other)
}
