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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testKid = "test-key-id"

type authFixture struct {
	key     *rsa.PrivateKey
	jwks    *httptest.Server
	handler http.Handler
	called  *bool
}

func newCert(t *testing.T, key *rsa.PrivateKey) string {
	t.Helper()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "mealbot-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(der)
}

func newAuthFixture(t *testing.T) *authFixture {
	t.Helper()
	// Pin Auth0 settings so ambient AUTH0_* env vars cannot change the expected iss/aud.
	t.Setenv("AUTH0_ISSUER", Issuer)
	t.Setenv("AUTH0_AUDIENCE", Audience)
	t.Setenv("AUTH0_JWKS_URL", JSONWebKeySet)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	cert := newCert(t, key)

	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Jwks{Keys: []JSONWebKeys{
			{Kty: "RSA", Kid: "other-key", Use: "sig", X5c: []string{"AAAA"}},
			{Kty: "RSA", Kid: testKid, Use: "sig", X5c: []string{cert}},
		}})
	}))
	t.Cleanup(jwks.Close)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })
	return &authFixture{key: key, jwks: jwks, handler: NewAuthHandler(next, jwks.URL), called: &called}
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": Issuer,
		"aud": []string{Audience, "https://mealbot.auth0.com/userinfo"},
		"sub": "auth0|123",
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Add(-time.Minute).Unix(),
	}
}

func signToken(t *testing.T, method jwt.SigningMethod, key interface{}, kid string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(method, claims)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	s, err := tok.SignedString(key)
	require.NoError(t, err)
	return s
}

func (f *authFixture) do(token string) {
	*f.called = false
	req := httptest.NewRequest(http.MethodGet, "/members?org=x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	f.handler.ServeHTTP(httptest.NewRecorder(), req)
}

func TestAuthAcceptsValidToken(t *testing.T) {
	f := newAuthFixture(t)
	f.do(signToken(t, jwt.SigningMethodRS256, f.key, testKid, validClaims()))
	assert.True(t, *f.called)
}

func TestAuthRejectsInvalidTokens(t *testing.T) {
	f := newAuthFixture(t)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mut := func(fn func(c jwt.MapClaims)) jwt.MapClaims {
		c := validClaims()
		fn(c)
		return c
	}

	cert := newCert(t, f.key)
	certDER, err := base64.StdEncoding.DecodeString(cert)
	require.NoError(t, err)

	cases := map[string]string{
		"expired": signToken(t, jwt.SigningMethodRS256, f.key, testKid,
			mut(func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() })),
		"wrong issuer": signToken(t, jwt.SigningMethodRS256, f.key, testKid,
			mut(func(c jwt.MapClaims) { c["iss"] = "https://evil.example.com/" })),
		"missing issuer": signToken(t, jwt.SigningMethodRS256, f.key, testKid,
			mut(func(c jwt.MapClaims) { delete(c, "iss") })),
		"wrong audience": signToken(t, jwt.SigningMethodRS256, f.key, testKid,
			mut(func(c jwt.MapClaims) { c["aud"] = []string{"https://other.example.com/"} })),
		"missing audience": signToken(t, jwt.SigningMethodRS256, f.key, testKid,
			mut(func(c jwt.MapClaims) { delete(c, "aud") })),
		"signed by another key": signToken(t, jwt.SigningMethodRS256, otherKey, testKid, validClaims()),
		"unknown kid":           signToken(t, jwt.SigningMethodRS256, f.key, "nope", validClaims()),
		"missing kid":           signToken(t, jwt.SigningMethodRS256, f.key, "", validClaims()),
		"RS384 not allowed":     signToken(t, jwt.SigningMethodRS384, f.key, testKid, validClaims()),
		"HS256 key confusion":   signToken(t, jwt.SigningMethodHS256, certDER, testKid, validClaims()),
		"alg none": signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, testKid,
			validClaims()),
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			f.do(token)
			assert.False(t, *f.called)
		})
	}
}

func TestAuthRejectsWhenJWKSUnavailable(t *testing.T) {
	f := newAuthFixture(t)
	f.jwks.Close()
	f.do(signToken(t, jwt.SigningMethodRS256, f.key, testKid, validClaims()))
	assert.False(t, *f.called)
}

func TestAuthBearerSchemeIsCaseInsensitive(t *testing.T) {
	f := newAuthFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/members", nil)
	req.Header.Set("Authorization", "bearer "+signToken(t, jwt.SigningMethodRS256, f.key, testKid, validClaims()))
	f.handler.ServeHTTP(httptest.NewRecorder(), req)
	assert.True(t, *f.called)
}

func TestGetPEMCertificateSkipsKeysWithoutX5c(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Jwks{Keys: []JSONWebKeys{{Kid: testKid}}})
	}))
	defer srv.Close()
	_, err := getPEMCertificate(&jwt.Token{Header: map[string]interface{}{"kid": testKid}}, srv.URL)
	assert.Error(t, err)
}
