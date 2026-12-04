package main

// DuplicateKeyErr : Error message when user tries to insert row with duplicate key
const DuplicateKeyErr = "duplicate key value violates unique constraint"

// LocalDBConnection :
var LocalDBConnection = DBConnection{
	User:   "johnamadeodaniswara",
	DBName: "mealbot",
}
