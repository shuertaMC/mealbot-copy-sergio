package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/johnamadeo/mealbot/internal/config"
)

const (
	// InvalidAccessToken : Message to show if invalid access is invalid
	InvalidAccessToken = "Invalid access token"
	// Issuer : Default value of the 'iss' claim in a JSON Web Token https://jwt.io/introduction/ (override with AUTH0_ISSUER)
	Issuer = config.DefaultAuth0Issuer
	// Audience : Default value of the 'aud' claim in a JSON Web Token https://jwt.io/introduction/ (override with AUTH0_AUDIENCE)
	Audience = config.DefaultAuth0Audience
	// JSONWebKeySet : Default location of keys containing public keys used for verifying any JSON Web Token issued by the authorization server https://auth0.com/docs/jwks (override with AUTH0_JWKS_URL)
	JSONWebKeySet = config.DefaultAuth0JWKSURL
	// SigningAlgorithm : The only JWT signing algorithm accepted
	SigningAlgorithm = "RS256"
)

// CustomJWTMiddleware : HTTP Handler w/ authentication capabilities
type CustomJWTMiddleware struct {
	// Keyfunc : Retrieves the public key used to verify the token's signature
	Keyfunc jwt.Keyfunc
	// Parser : Enforces the allowed signing methods and the issuer/audience claims
	Parser *jwt.Parser
}

// Handler : Start HTTP server if JWT is valid; else return
func (mw *CustomJWTMiddleware) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := mw.CheckJWT(w, r)
		if err != nil {
			slog.Warn("rejected request", "error", err, "path", r.URL.Path)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// CheckJWT : Validate JWT sent to server
func (mw *CustomJWTMiddleware) CheckJWT(
	w http.ResponseWriter,
	r *http.Request,
) error {
	// preflight request
	if r.Method == "OPTIONS" {
		return nil
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return errors.New("no authorization header")
	}

	authStr := strings.Split(authHeader, " ")
	if len(authStr) != 2 || strings.ToLower(authStr[0]) != "bearer" {
		return errors.New("authorization header format must be Bearer {token}")
	}

	parsedToken, err := mw.Parser.Parse(authStr[1], mw.Keyfunc)
	if err != nil {
		return err
	}

	if !parsedToken.Valid {
		return errors.New("token is invalid")
	}

	return nil
}

// Jwks :
type Jwks struct {
	Keys []JSONWebKeys `json:"keys"`
}

// JSONWebKeys : https://auth0.com/docs/jwks
type JSONWebKeys struct {
	Kty string   `json:"kty"`
	Kid string   `json:"kid"`
	Use string   `json:"use"`
	N   string   `json:"n"`
	E   string   `json:"e"`
	X5c []string `json:"x5c"`
}

// GetFakeAuthHandler : Return handler w/o wrapping it w/ authentication; for testing
func GetFakeAuthHandler(handler http.Handler) http.Handler {
	return handler
}

// GetAuthHandler : Create handler w/ authentication logic for validating JWT sent to server
func GetAuthHandler(handler http.Handler) http.Handler {
	return NewAuthHandler(handler, config.Load().Auth0.JWKSURL)
}

// NewAuthHandler : Like GetAuthHandler, but fetches the signing keys from the given JWKS URL
func NewAuthHandler(handler http.Handler, jwksURL string) http.Handler {
	auth0 := config.Load().Auth0
	mw := &CustomJWTMiddleware{
		Keyfunc: newKeyfunc(jwksURL),
		// Only RS256 is accepted (guards against the 'none' and HMAC key confusion attacks described in
		// https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/),
		// and the issuer and audience claims must match.
		Parser: jwt.NewParser(
			jwt.WithValidMethods([]string{SigningAlgorithm}),
			jwt.WithIssuer(auth0.Issuer),
			jwt.WithAudience(auth0.Audience),
		),
	}

	return mw.Handler(handler)
}

// newKeyfunc : Create a key retrieval function that looks up the token's public key in the JWKS at jwksURL
func newKeyfunc(jwksURL string) jwt.Keyfunc {
	return func(token *jwt.Token) (interface{}, error) {
		cert, err := getPEMCertificate(token, jwksURL)
		if err != nil {
			return nil, errors.New("PEM certificate failed")
		}

		result, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cert))
		if err != nil {
			return nil, errors.New("failed to parse RSA public key from PEM certificate")
		}

		return result, nil
	}
}

// https://support.quovadisglobal.com/kb/a37/what-is-pem-format.aspx
func getPEMCertificate(token *jwt.Token, jwksURL string) (string, error) {
	cert := ""

	resp, err := http.Get(jwksURL)
	if err != nil {
		return cert, err
	}
	defer resp.Body.Close()

	var jwks = Jwks{}
	err = json.NewDecoder(resp.Body).Decode(&jwks)
	if err != nil {
		return cert, err
	}

	for k := range jwks.Keys {
		if token.Header["kid"] == jwks.Keys[k].Kid && len(jwks.Keys[k].X5c) > 0 {
			cert = "-----BEGIN CERTIFICATE-----\n" +
				jwks.Keys[k].X5c[0] +
				"\n-----END CERTIFICATE-----"
		}
	}

	if cert == "" {
		err := errors.New("unable to find appropriate key")
		return cert, err
	}

	return cert, nil
}
