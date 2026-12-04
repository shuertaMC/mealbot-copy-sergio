package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func signToken(t *testing.T, key *rsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key"
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func newTestMiddleware(pubPEM string) *CustomJWTMiddleware {
	return &CustomJWTMiddleware{
		ValidationKeyGetter: newValidationKeyGetter(func(*jwt.Token) (string, error) { return pubPEM, nil }),
		SigningMethod:       jwt.SigningMethodRS256,
	}
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": Issuer,
		"aud": []string{Audience},
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func TestVerifyAudience(t *testing.T) {
	tests := []struct {
		name    string
		claims  jwt.MapClaims
		wantErr bool
	}{
		{"array match", jwt.MapClaims{"aud": []string{"other", Audience}}, false},
		{"string aud rejected (origin behavior)", jwt.MapClaims{"aud": Audience}, true},
		{"no match", jwt.MapClaims{"aud": []string{"other"}}, true},
		{"missing", jwt.MapClaims{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifyAudience(tt.claims, Audience)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVerifyIssuer(t *testing.T) {
	if err := verifyIssuer(jwt.MapClaims{"iss": Issuer}, Issuer); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := verifyIssuer(jwt.MapClaims{"iss": "evil"}, Issuer); err == nil {
		t.Error("expected error for wrong issuer")
	}
	if err := verifyIssuer(jwt.MapClaims{}, Issuer); err == nil {
		t.Error("expected error for missing issuer")
	}
}

func TestCheckJWT(t *testing.T) {
	key, pubPEM := newTestKey(t)
	otherKey, _ := newTestKey(t)
	mw := newTestMiddleware(pubPEM)

	expired := validClaims()
	expired["exp"] = time.Now().Add(-time.Hour).Unix()
	badAud := validClaims()
	badAud["aud"] = []string{"other"}
	badIss := validClaims()
	badIss["iss"] = "evil"

	tests := []struct {
		name    string
		method  string
		header  string
		wantErr bool
	}{
		{"valid", "GET", "Bearer " + signToken(t, key, validClaims()), false},
		{"valid lowercase scheme", "GET", "bearer " + signToken(t, key, validClaims()), false},
		{"preflight skips auth", "OPTIONS", "", false},
		{"no header", "GET", "", true},
		{"wrong scheme format", "GET", "Token abc", true},
		{"garbage token", "GET", "Bearer not.a.jwt", true},
		{"expired", "GET", "Bearer " + signToken(t, key, expired), true},
		{"bad audience", "GET", "Bearer " + signToken(t, key, badAud), true},
		{"bad issuer", "GET", "Bearer " + signToken(t, key, badIss), true},
		{"wrong signing key", "GET", "Bearer " + signToken(t, otherKey, validClaims()), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			err := mw.CheckJWT(httptest.NewRecorder(), r)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckJWTRejectsWrongAlgorithm(t *testing.T) {
	_, pubPEM := newTestKey(t)
	mw := newTestMiddleware(pubPEM)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+signed)
	if err := mw.CheckJWT(httptest.NewRecorder(), r); err == nil {
		t.Error("expected HS256 token to be rejected")
	}
}

func TestKeyGetterCertFailures(t *testing.T) {
	_, pubPEM := newTestKey(t)
	token := &jwt.Token{Claims: validClaims(), Header: map[string]interface{}{}}

	_, err := newValidationKeyGetter(func(*jwt.Token) (string, error) { return "", errors.New("boom") })(token)
	if err == nil || !strings.Contains(err.Error(), "PEM Certificate failed") {
		t.Errorf("unexpected error: %v", err)
	}
	_, err = newValidationKeyGetter(func(*jwt.Token) (string, error) { return "garbage", nil })(token)
	if err == nil || !strings.Contains(err.Error(), "Failed to parse RSA public key") {
		t.Errorf("unexpected error: %v", err)
	}
	k, err := newValidationKeyGetter(func(*jwt.Token) (string, error) { return pubPEM, nil })(token)
	if err != nil || k == nil {
		t.Errorf("expected key, got %v, %v", k, err)
	}
}

func TestHandlerBlocksInvalidAndPassesValid(t *testing.T) {
	key, pubPEM := newTestKey(t)
	mw := newTestMiddleware(pubPEM)

	called := false
	h := mw.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if called {
		t.Error("handler called without a token")
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+signToken(t, key, validClaims()))
	h.ServeHTTP(httptest.NewRecorder(), r)
	if !called {
		t.Error("handler not called with a valid token")
	}
}

func TestGetFakeAuthHandlerPassesThrough(t *testing.T) {
	called := false
	h := GetFakeAuthHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if !called {
		t.Error("fake auth handler should pass through")
	}
}
