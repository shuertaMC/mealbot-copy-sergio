package server

import (
	"os"
	"testing"
)

func TestDataSourceName(t *testing.T) {
	conn := LocalDBConnection{User: "u", DBName: "d"}

	t.Setenv("DATABASE_URL", "")
	// Unset it so the local settings apply.
	os.Unsetenv("DATABASE_URL")
	want := "user=u dbname=d sslmode=disable"
	if got := dataSourceName(conn); got != want {
		t.Errorf("local = %q, want %q", got, want)
	}

	t.Setenv("DATABASE_URL", "postgres://example/db")
	if got := dataSourceName(conn); got != "postgres://example/db" {
		t.Errorf("DATABASE_URL override = %q", got)
	}
}

func TestCreateDBConnectionDoesNotDial(t *testing.T) {
	db, err := CreateDBConnection(LocalDBConnection{User: "u", DBName: "d"})
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
}
