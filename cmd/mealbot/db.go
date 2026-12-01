package main

import (
	"database/sql"

	"github.com/johnamadeo/mealbot/internal/config"
	"github.com/johnamadeo/mealbot/internal/dbconn"
)

// DuplicateKeyErr : Error message when user tries to insert row with duplicate key
const DuplicateKeyErr = dbconn.DuplicateKeyMessage

// DBConnection : Database settings loaded from the environment (DB_USER, DB_NAME, DATABASE_URL)
func DBConnection() dbconn.LocalConfig {
	db := config.Load().DB
	return dbconn.LocalConfig{
		User:   db.User,
		DBName: db.Name,
		URL:    db.URL,
	}
}

// openDB : Open a database handle using the environment-configured connection settings
func openDB() (*sql.DB, error) {
	return dbconn.Open(DBConnection())
}
