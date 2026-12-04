package jwtmiddleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("secret")

func newHandler(opts Options) http.Handler {
	opts.Keyfunc = func(*jwt.Token) (interface{}, error) { return secret, nil }
	opts.ParserOptions = []jwt.ParserOption{jwt.WithValidMethods([]string{"HS256"})}
	return New(opts).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func signed(t *testing.T) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "x"}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func do(h http.Handler, method, header string) int {
	req := httptest.NewRequest(method, "/", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestHandler(t *testing.T) {
	h := newHandler(Options{})
	tok := signed(t)
	cases := []struct {
		name, method, header string
		want                 int
	}{
		{"valid", http.MethodGet, "Bearer " + tok, http.StatusOK},
		{"lowercase scheme", http.MethodGet, "bearer " + tok, http.StatusOK},
		{"missing header", http.MethodGet, "", http.StatusUnauthorized},
		{"malformed header", http.MethodGet, "Token " + tok, http.StatusUnauthorized},
		{"invalid token", http.MethodGet, "Bearer nope", http.StatusUnauthorized},
		{"options passes through", http.MethodOptions, "", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := do(h, tc.method, tc.header); got != tc.want {
				t.Errorf("status = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestEnableAuthOnOptions(t *testing.T) {
	h := newHandler(Options{EnableAuthOnOptions: true})
	if got := do(h, http.MethodOptions, ""); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", got)
	}
}

func TestCustomErrorHandler(t *testing.T) {
	h := newHandler(Options{ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
		w.WriteHeader(http.StatusTeapot)
	}})
	if got := do(h, http.MethodGet, ""); got != http.StatusTeapot {
		t.Errorf("status = %d, want 418", got)
	}
}

func TestFromAuthHeaderEmpty(t *testing.T) {
	tok, err := FromAuthHeader(httptest.NewRequest(http.MethodGet, "/", nil))
	if tok != "" || err != nil {
		t.Errorf("got %q, %v", tok, err)
	}
}
