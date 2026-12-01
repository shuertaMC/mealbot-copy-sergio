package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// markerMiddleware : stands in for the auth/CORS chain; marks every request it sees and blocks the core handler
func markerMiddleware() Middleware {
	return Middleware{
		MiddlewareHandlers: [](func(http.Handler) http.Handler){
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Through-Middleware", "yes")
					w.WriteHeader(http.StatusTeapot)
				})
			},
		},
	}
}

func TestHealthHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	HealthHandler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
}

func TestServeMuxRouting(t *testing.T) {
	staticDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(staticDir, "hello.txt"), []byte("hi"), 0o644))
	mux := newServeMux(markerMiddleware(), staticDir)

	do := func(method, target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
		return rec
	}

	t.Run("health bypasses middleware", func(t *testing.T) {
		rec := do(http.MethodGet, "/health")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("X-Through-Middleware"))
		assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
	})

	t.Run("health only answers GET", func(t *testing.T) {
		assert.Equal(t, http.StatusMethodNotAllowed, do(http.MethodPost, "/health").Code)
	})

	for _, path := range []string{"/members", "/orgs", "/org", "/crossmatchtrait", "/rounds", "/round", "/pairs"} {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions} {
			t.Run(method+" "+path+" goes through middleware", func(t *testing.T) {
				rec := do(method, path)
				assert.Equal(t, http.StatusTeapot, rec.Code)
				assert.Equal(t, "yes", rec.Header().Get("X-Through-Middleware"))
			})
		}
	}

	t.Run("API paths are exact", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, do(http.MethodGet, "/members/").Code)
		assert.Equal(t, http.StatusNotFound, do(http.MethodGet, "/memberships").Code)
	})

	t.Run("static files are served without middleware", func(t *testing.T) {
		rec := do(http.MethodGet, "/hello.txt")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "hi", rec.Body.String())
		assert.Empty(t, rec.Header().Get("X-Through-Middleware"))
	})
}

func TestNewHTTPServerTimeouts(t *testing.T) {
	srv := newHTTPServer(":0", http.NotFoundHandler())
	assert.Equal(t, ReadHeaderTimeout, srv.ReadHeaderTimeout)
	assert.Equal(t, ReadTimeout, srv.ReadTimeout)
	assert.Equal(t, WriteTimeout, srv.WriteTimeout)
	assert.Equal(t, IdleTimeout, srv.IdleTimeout)
}

func TestServeGracefulShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := newHTTPServer(ln.Addr().String(), newServeMux(markerMiddleware(), t.TempDir()))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, srv, ln) }()

	resp, err := http.Get("http://" + ln.Addr().String() + "/health")
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.JSONEq(t, `{"status":"ok"}`, string(body))

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}

	_, err = http.Get("http://" + ln.Addr().String() + "/health")
	assert.Error(t, err)
}

// TestServeMuxWithRealMiddleware : the production middleware chain in front of the real mux. None of these
// requests reaches a handler that needs the database.
func TestServeMuxWithRealMiddleware(t *testing.T) {
	mw := Middleware{
		MiddlewareHandlers: [](func(http.Handler) http.Handler){GetAuthHandler, GetCorsHandler},
	}
	mux := newServeMux(mw, t.TempDir())

	t.Run("health needs no token", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
	})

	t.Run("API route without token never reaches the handler", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/members?org=ysc", nil))
		// auth rejects silently: no handler output (a handler would answer 200 with JSON or an error body)
		assert.Empty(t, rec.Body.String())
	})

	t.Run("preflight passes auth and gets CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/members", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "http://localhost:3000", rec.Header().Get("Access-Control-Allow-Origin"))
		assert.Empty(t, rec.Body.String())
	})
}
