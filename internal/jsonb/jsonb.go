// Package jsonb provides a type for reading and writing Postgres JSONB columns through database/sql.
// Reimplemented to replace the former github.com/johnamadeo/server helpers (its license was not verified, so no code was copied from it).
package jsonb

import (
	"database/sql/driver"
	"errors"
	"fmt"
)

// JSONB : Raw JSON document stored in a Postgres JSONB column
type JSONB []byte

var (
	_ driver.Valuer = JSONB(nil)
)

// IsNull : True if the document is empty or the JSON literal null
func (j JSONB) IsNull() bool {
	return len(j) == 0 || string(j) == "null"
}

// Value : Implements driver.Valuer; null documents are stored as SQL NULL
func (j JSONB) Value() (driver.Value, error) {
	if j.IsNull() {
		return nil, nil
	}
	return string(j), nil
}

// Scan : Implements sql.Scanner; copies the column value since the driver may reuse its buffer
func (j *JSONB) Scan(value interface{}) error {
	switch v := value.(type) {
	case nil:
		*j = nil
	case []byte:
		*j = append((*j)[:0], v...)
	case string:
		*j = append((*j)[:0], v...)
	default:
		return fmt.Errorf("jsonb: cannot scan value of type %T", value)
	}
	return nil
}

// MarshalJSON : Implements json.Marshaler; a nil document is encoded as null
func (j JSONB) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

// UnmarshalJSON : Implements json.Unmarshaler; stores a copy of data
func (j *JSONB) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("jsonb: UnmarshalJSON on nil pointer")
	}
	*j = append((*j)[:0], data...)
	return nil
}
