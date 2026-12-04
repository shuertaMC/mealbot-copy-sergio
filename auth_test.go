package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testKid = "test-kid"

type authFixture struct {
	key     *rsa.PrivateKey
	cfg     AuthConfig
	handler http.Handler
}

func newAuthFixture(t *testing.T) *authFixture {
	t.Helper()

	key := mustKey(t)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "mealbot-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	jwks := Jwks{Keys: []JSONWebKeys{{
		Kty: "RSA",
		Kid: testKid,
		Use: "sig",
		X5c: []string{base64.StdEncoding.EncodeToString(der)},
	}}}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jwks)
	}))
	t.Cleanup(jwksServer.Close)

	cfg := AuthConfig{
		Issuer:        "https://issuer.test/",
		Audience:      "https://audience.test/",
		JSONWebKeySet: jwksServer.URL,
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return &authFixture{key: key, cfg: cfg, handler: NewAuthHandler(cfg, next)}
}

func (f *authFixture) claims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": f.cfg.Issuer,
		"aud": []string{f.cfg.Audience},
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func (f *authFixture) sign(t *testing.T, method jwt.SigningMethod, claims jwt.MapClaims, key interface{}) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	token.Header["kid"] = testKid
	s, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (f *authFixture) do(header string) int {
	req := httptest.NewRequest(http.MethodGet, "/members", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec.Code
}

func TestAuthHandler(t *testing.T) {
	f := newAuthFixture(t)

	expired := f.claims()
	expired["exp"] = time.Now().Add(-time.Hour).Unix()
	badIss := f.claims()
	badIss["iss"] = "https://evil.test/"
	badAud := f.claims()
	badAud["aud"] = []string{"https://other.test/"}
	strAud := f.claims()
	strAud["aud"] = f.cfg.Audience
	noExp := f.claims()
	delete(noExp, "exp")

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"valid", "Bearer " + f.sign(t, jwt.SigningMethodRS256, f.claims(), f.key), http.StatusOK},
		{"valid lowercase scheme", "bearer " + f.sign(t, jwt.SigningMethodRS256, f.claims(), f.key), http.StatusOK},
		{"expired", "Bearer " + f.sign(t, jwt.SigningMethodRS256, expired, f.key), http.StatusUnauthorized},
		{"bad issuer", "Bearer " + f.sign(t, jwt.SigningMethodRS256, badIss, f.key), http.StatusUnauthorized},
		{"string audience", "Bearer " + f.sign(t, jwt.SigningMethodRS256, strAud, f.key), http.StatusOK},
		{"missing exp", "Bearer " + f.sign(t, jwt.SigningMethodRS256, noExp, f.key), http.StatusUnauthorized},
		{"bad audience", "Bearer " + f.sign(t, jwt.SigningMethodRS256, badAud, f.key), http.StatusUnauthorized},
		{"wrong algorithm HS256", "Bearer " + f.sign(t, jwt.SigningMethodHS256, f.claims(), []byte("secret")), http.StatusUnauthorized},
		{"wrong algorithm RS384", "Bearer " + f.sign(t, jwt.SigningMethodRS384, f.claims(), f.key), http.StatusUnauthorized},
		{"alg none", "Bearer " + f.sign(t, jwt.SigningMethodNone, f.claims(), jwt.UnsafeAllowNoneSignatureType), http.StatusUnauthorized},
		{"signed by other key", "Bearer " + f.sign(t, jwt.SigningMethodRS256, f.claims(), mustKey(t)), http.StatusUnauthorized},
		{"missing header", "", http.StatusUnauthorized},
		{"malformed header", "Token abc", http.StatusUnauthorized},
		{"garbage token", "Bearer not.a.jwt", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := f.do(tc.header); got != tc.want {
				t.Errorf("status = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAuthHandlerPreflightPassesThrough(t *testing.T) {
	f := newAuthFixture(t)
	req := httptest.NewRequest(http.MethodOptions, "/members", nil)
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("OPTIONS status = %d, want 200", rec.Code)
	}
}

func mustKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
