package main

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/johnamadeo/mealbot/internal/httpx"
)

func LogAndWriteErr(w http.ResponseWriter, err error, status int, function string) {
	slog.Error(
		err.Error(),
		"status", status,
		"function", function,
	)
	w.WriteHeader(status)
	w.Write(httpx.ErrToBytes(err))
}

func LogAndWrite(w http.ResponseWriter, bytes []byte, status int, function string) {
	slog.Debug(
		http.StatusText(status),
		"status", status,
		"function", function,
	)
	w.Write(bytes)
}

func LogAndWriteStatusBadRequest(w http.ResponseWriter, err error, function string) {
	LogAndWriteErr(w, err, http.StatusBadRequest, function)
}

func LogAndWriteStatusInternalServerError(w http.ResponseWriter, err error, function string) {
	LogAndWriteErr(w, err, http.StatusInternalServerError, function)
}

func LogAndWriteStatusMethodNotAllowed(w http.ResponseWriter, method string, function string) {
	LogAndWriteErr(
		w,
		errors.New("Only "+method+" requests are allowed at this route"),
		http.StatusMethodNotAllowed,
		function,
	)
}
