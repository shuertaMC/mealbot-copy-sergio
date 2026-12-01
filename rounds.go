package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/johnamadeo/mealbot/internal/dbconn"
	"github.com/johnamadeo/mealbot/internal/httpx"
)

const (
	// TimestampFormat : Postgres timestamp string template patterns can be found in https://www.postgresql.org/docs/8.1/functions-formatting.html
	TimestampFormat = "YYYY-MM-DD HH24:MI:ssZ"
)

// GetRoundsResponse : Data structure for storing the dates for each round
type GetRoundsResponse struct {
	Rounds []string `json:"rounds"`
}

// AddRoundHandler : HTTP handler for scheduling a new round on a certain date
func AddRoundHandler(w http.ResponseWriter, r *http.Request) {
	function := "AddRoundHandler"
	if r.Method != "POST" {
		LogAndWriteErr(
			w,
			errors.New("Only POST requests are allowed at this route"),
			http.StatusMethodNotAllowed,
			function,
		)
		return
	}

	// TODO: Verify 'round' is a datestring in the YYYY-MM-DDTHH:mm:ss[Z] format
	values, err := getQueryParams(r, []string{"org", "round"})
	if err != nil {
		LogAndWriteStatusBadRequest(w, err, function)
		return
	}

	orgname := values[0]
	roundDate := values[1]

	err = addRound(r.Context(), orgname, roundDate)
	if err != nil {
		LogAndWriteStatusBadRequest(w, err, function)
		return
	}

	LogAndWrite(
		w,
		httpx.StrToBytes("Successfully scheduled a new round"),
		http.StatusCreated,
		function,
	)
}

// GetRoundsHandler : HTTP handler for retrieving the dates for all rounds scheduled
func GetRoundsHandler(w http.ResponseWriter, r *http.Request) {
	function := "GetRoundsHandler"
	if r.Method != "GET" {
		LogAndWriteErr(
			w,
			errors.New("Only GET requests are allowed at this route"),
			http.StatusMethodNotAllowed,
			function,
		)
		return
	}

	orgname, err := getQueryParam(r, "org")
	if err != nil {
		LogAndWriteStatusBadRequest(w, err, function)
		return
	}

	rounds, err := getRoundsFromDB(r.Context(), orgname)
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	resp := GetRoundsResponse{Rounds: rounds}
	bytes, err := json.Marshal(resp)
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	LogAndWrite(w, bytes, http.StatusOK, function)
}

// RoundHandler : Combined HTTP handler for rounds
func RoundHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		_, err := getQueryParam(r, "roundId")
		if err != nil {
			AddRoundHandler(w, r)
		} else {
			RescheduleRoundHandler(w, r)
		}
	} else if r.Method == "DELETE" {
		RemoveRoundHandler(w, r)
	} else {
		LogAndWriteErr(
			w,
			errors.New("Only POST and DELETE requests are allowed at this route"),
			http.StatusMethodNotAllowed,
			"RoundHandler",
		)
		return
	}
}

func getRoundsFromDB(ctx context.Context, orgname string) ([]string, error) {
	db, err := dbconn.Open(LocalDBConnection)
	if err != nil {
		return []string{}, err
	}
	defer db.Close()

	rows, err := db.QueryContext(
		ctx,
		"SELECT to_char(scheduled_date, $1) FROM rounds WHERE organization = $2 ORDER BY id ASC",
		TimestampFormat,
		orgname,
	)
	if err != nil {
		return []string{}, err
	}
	defer rows.Close()

	rounds := []string{}
	for rows.Next() {
		var roundDate string
		err = rows.Scan(&roundDate)
		if err != nil {
			return []string{}, err
		}

		rounds = append(rounds, roundDate)
	}
	if err := rows.Err(); err != nil {
		return []string{}, err
	}

	return rounds, nil
}

// RemoveRoundHandler : HTTP handler for cancelling a previously scheduled round
func RemoveRoundHandler(w http.ResponseWriter, r *http.Request) {
	function := "RemoveRoundHandler"
	if r.Method != "DELETE" {
		LogAndWriteErr(
			w,
			errors.New("Only DELETE requests are allowed at this route"),
			http.StatusMethodNotAllowed,
			function,
		)
		return
	}

	values, err := getQueryParams(r, []string{"org", "roundId"})
	if err != nil {
		LogAndWriteStatusBadRequest(w, err, function)
		return
	}

	orgname := values[0]
	roundID, err := strconv.Atoi(values[1])
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	err = removeRound(r.Context(), orgname, roundID)
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	LogAndWrite(
		w,
		httpx.StrToBytes("Successfully removed round"),
		http.StatusCreated,
		function,
	)
}

// RescheduleRoundHandler : HTTP handler for rescheduling the date of a particular round
func RescheduleRoundHandler(w http.ResponseWriter, r *http.Request) {
	function := "RescheduleRoundHandler"
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write(httpx.StrToBytes("Only POST requests are allowed at this route"))
		return
	}

	values, err := getQueryParams(r, []string{"org", "round", "roundId"})
	if err != nil {
		LogAndWriteStatusBadRequest(w, err, function)
		return
	}

	orgname := values[0]
	roundDate := values[1]
	roundID, err := strconv.Atoi(values[2])
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	err = rescheduleRound(r.Context(), orgname, roundDate, roundID)
	if err != nil {
		LogAndWriteStatusInternalServerError(w, err, function)
		return
	}

	LogAndWrite(
		w,
		httpx.StrToBytes("Succesfully changed date of the round"),
		http.StatusCreated,
		function,
	)
}

func addRound(ctx context.Context, orgname string, roundDate string) error {
	db, err := dbconn.Open(LocalDBConnection)
	if err != nil {
		return err
	}
	defer db.Close()

	rows, err := db.QueryContext(
		ctx,
		"SELECT MAX(id) FROM rounds WHERE organization = $1",
		orgname,
	)

	if err != nil {
		return err
	}
	defer rows.Close()

	// MAX(id) is NULL when the organization has no rounds yet, in which case the next round id is 0
	maxRoundID := -1
	for rows.Next() {
		var maxID sql.NullInt64
		err := rows.Scan(&maxID)
		if err != nil {
			return err
		}
		if maxID.Valid {
			maxRoundID = int(maxID.Int64)
		}
		break
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO rounds (organization, id, scheduled_date, done) VALUES ($1, $2, $3, $4)",
		orgname,
		maxRoundID+1,
		roundDate,
		false,
	)
	if err != nil {
		return err
	}

	return nil
}

func removeRound(ctx context.Context, orgname string, roundID int) error {
	db, err := dbconn.Open(LocalDBConnection)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.ExecContext(
		ctx,
		"DELETE FROM rounds WHERE organization = $1 AND id = $2",
		orgname,
		roundID,
	)
	if err != nil {
		return err
	}

	for {
		result, err := db.ExecContext(
			ctx,
			"UPDATE rounds SET id = $1 WHERE organization = $2 AND id = $3",
			roundID,
			orgname,
			roundID+1,
		)
		if err != nil {
			return err
		}
		if numRows, _ := result.RowsAffected(); numRows == 0 {
			break
		}

		roundID++
	}

	return nil
}

func rescheduleRound(ctx context.Context, orgname string, roundDate string, roundID int) error {
	db, err := dbconn.Open(LocalDBConnection)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.ExecContext(
		ctx,
		"UPDATE rounds SET scheduled_date = $1 WHERE organization = $2 AND id = $3",
		roundDate,
		orgname,
		roundID,
	)
	if err != nil {
		return err
	}

	return nil
}
