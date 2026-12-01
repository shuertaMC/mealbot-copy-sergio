package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	newServeMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %q", got)
	}
}

func TestProtectedRoutesRejectUnauthenticated(t *testing.T) {
	mux := newServeMux()
	routes := []string{"/members", "/orgs", "/org", "/crossmatchtrait", "/rounds", "/round", "/pairs"}
	for _, route := range routes {
		for _, hdr := range []string{"", "Basic abc", "Bearer"} {
			req := httptest.NewRequest(http.MethodGet, route, nil)
			if hdr != "" {
				req.Header.Set("Authorization", hdr)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Body.Len() != 0 {
				t.Errorf("%s (auth %q): handler reached without valid auth, body = %q", route, hdr, rec.Body.String())
			}
		}
	}
}

func TestStaticFilesServedWithoutAuth(t *testing.T) {
	rec := httptest.NewRecorder()
	newServeMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/privacy.html", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Error("expected static file body")
	}
}
