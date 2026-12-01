package main

import "testing"

func TestApplyDBConfig(t *testing.T) {
	orig := LocalDBConnection
	t.Cleanup(func() { LocalDBConnection = orig })

	applyDBConfig(Config{DBUser: "me", DBName: "db"})
	if LocalDBConnection.User != "me" || LocalDBConnection.DBName != "db" {
		t.Errorf("got %+v, want User=me DBName=db", LocalDBConnection)
	}

	applyDBConfig(Config{DBUser: "postgres", DBName: "mealbot"})
	if LocalDBConnection.User != "postgres" || LocalDBConnection.DBName != "mealbot" {
		t.Errorf("got %+v, want User=postgres DBName=mealbot", LocalDBConnection)
	}
}
