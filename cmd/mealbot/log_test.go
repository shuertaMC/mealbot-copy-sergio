package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogAndWriteErr(t *testing.T) {
	rec := httptest.NewRecorder()
	LogAndWriteErr(rec, errors.New("boom"), http.StatusTeapot, "test")
	assert.Equal(t, http.StatusTeapot, rec.Code)
	assert.JSONEq(t, `{"Message":"boom"}`, rec.Body.String())
}

func TestLogAndWrite(t *testing.T) {
	rec := httptest.NewRecorder()
	LogAndWrite(rec, []byte("ok"), http.StatusCreated, "test")
	assert.Equal(t, "ok", rec.Body.String())
}
