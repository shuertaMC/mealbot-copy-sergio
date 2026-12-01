package main

import "github.com/johnamadeo/server"

// DuplicateKeyErr : Error message when user tries to insert row with duplicate key
const DuplicateKeyErr = "duplicate key value violates unique constraint"

// LocalDBConnection : Local DB settings, populated from Config at startup.
// DATABASE_URL (when set) still takes precedence inside server.CreateDBConnection.
var LocalDBConnection server.LocalDBConnection

// applyDBConfig : Copy the DB settings of cfg into LocalDBConnection
func applyDBConfig(cfg Config) {
	LocalDBConnection = server.LocalDBConnection{
		User:   cfg.DBUser,
		DBName: cfg.DBName,
	}
}
