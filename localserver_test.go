package main

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestJSONBValue(t *testing.T) {
	tests := []struct {
		name string
		in   JSONB
		want interface{}
	}{
		{"nil", nil, nil},
		{"empty", JSONB{}, nil},
		{"json null", JSONB("null"), nil},
		{"object", JSONB(`{"a":1}`), `{"a":1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.Value()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Value() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJSONBScan(t *testing.T) {
	var j JSONB
	src := []byte(`{"a":1}`)
	if err := j.Scan(src); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(j) != `{"a":1}` {
		t.Errorf("Scan() = %s", j)
	}

	// Scan must copy: mutating the source must not change the result.
	src[0] = 'X'
	if string(j) != `{"a":1}` {
		t.Errorf("Scan() did not copy source, got %s", j)
	}

	if err := j.Scan(nil); err != nil || j != nil {
		t.Errorf("Scan(nil) = %v, %v; want nil value and no error", j, err)
	}

	if err := j.Scan("not bytes"); err == nil {
		t.Error("expected error for non-[]byte source")
	}
}

func TestJSONBMarshalUnmarshal(t *testing.T) {
	var nilJ JSONB
	b, err := nilJ.MarshalJSON()
	if err != nil || string(b) != "null" {
		t.Errorf("MarshalJSON(nil) = %s, %v", b, err)
	}

	b, err = JSONB(`{"a":1}`).MarshalJSON()
	if err != nil || string(b) != `{"a":1}` {
		t.Errorf("MarshalJSON() = %s, %v", b, err)
	}

	var j JSONB
	data := []byte(`{"b":2}`)
	if err := j.UnmarshalJSON(data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data[0] = 'X'
	if string(j) != `{"b":2}` {
		t.Errorf("UnmarshalJSON() did not copy data, got %s", j)
	}

	var nilPtr *JSONB
	if err := nilPtr.UnmarshalJSON([]byte("{}")); err == nil {
		t.Error("expected error for nil pointer receiver")
	}
}

func TestJSONBIsNull(t *testing.T) {
	if !JSONB(nil).IsNull() || !JSONB("null").IsNull() || !JSONB("").IsNull() {
		t.Error("expected nil/empty/null to be null")
	}
	if JSONB("{}").IsNull() {
		t.Error("expected {} to be non-null")
	}
}

func TestCreateLocalDBUrl(t *testing.T) {
	got := createLocalDBUrl(DBConnection{User: "u", DBName: "d"})
	want := "user=u dbname=d sslmode=disable"
	if got != want {
		t.Errorf("createLocalDBUrl() = %q, want %q", got, want)
	}
}

func TestCreateDBConnection(t *testing.T) {
	// sql.Open does not dial, so no database is needed.
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost/d?sslmode=disable")
	db, err := CreateDBConnection(DBConnection{User: "u", DBName: "d"})
	if err != nil || db == nil {
		t.Fatalf("CreateDBConnection() with DATABASE_URL = %v, %v", db, err)
	}
	db.Close()

	t.Setenv("DATABASE_URL", "")
	db, err = CreateDBConnection(DBConnection{User: "u", DBName: "d"})
	if err != nil || db == nil {
		t.Fatalf("CreateDBConnection() fallback = %v, %v", db, err)
	}
	db.Close()
}

func TestMessageEncoders(t *testing.T) {
	var m Message
	if err := json.Unmarshal(StrToBytes("hello"), &m); err != nil || m.Message != "hello" {
		t.Errorf("StrToBytes() decoded to %+v, %v", m, err)
	}
	m = Message{}
	if err := json.Unmarshal(ErrToBytes(errors.New("boom")), &m); err != nil || m.Message != "boom" {
		t.Errorf("ErrToBytes() decoded to %+v, %v", m, err)
	}
}
