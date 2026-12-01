package main

import (
	"github.com/johnamadeo/mealbot/internal/dbconn"
)

// DuplicateKeyErr : Error message when user tries to insert row with duplicate key
const DuplicateKeyErr = dbconn.DuplicateKeyMessage

// LocalDBConnection :
var LocalDBConnection = dbconn.LocalConfig{
	User:   "johnamadeodaniswara",
	DBName: "mealbot",
}
