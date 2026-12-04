package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/johnamadeo/mealbot/internal/jwtmiddleware"
)

const (
	// InvalidAccessToken : Message to show if invalid access is invalid
	InvalidAccessToken = "Invalid access token"
	// Issuer : Value of the 'iss' claim in a JSON Web Token https://jwt.io/introduction/
	Issuer = "https://mealbot.auth0.com/"
	// Audience : Value of the 'aud' claim in a JSON Web Token https://jwt.io/introduction/
	Audience = "https://mealbot-2.herokuapp.com/"
	// JSONWebKeySet : Location of keys containing public keys used for verifying any JSON Web Token issued by the authorization server https://auth0.com/docs/jwks
	JSONWebKeySet = "https://mealbot.auth0.com/.well-known/jwks.json"
)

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

// AuthConfig : Parameters used to validate JWTs; overridable for testing
type AuthConfig struct {
	Issuer        string
	Audience      string
	JSONWebKeySet string
}

// DefaultAuthConfig : Auth0 tenant used by Mealbot
var DefaultAuthConfig = AuthConfig{
	Issuer:        Issuer,
	Audience:      Audience,
	JSONWebKeySet: JSONWebKeySet,
}

// GetAuthHandler : Create handler w/ authentication logic for validating JWT sent to server
func GetAuthHandler(handler http.Handler) http.Handler {
	return NewAuthHandler(DefaultAuthConfig, handler)
}

// NewAuthHandler : Wrap handler so that it requires an RS256 JWT matching cfg
func NewAuthHandler(cfg AuthConfig, handler http.Handler) http.Handler {
	mw := jwtmiddleware.New(jwtmiddleware.Options{
		Keyfunc: cfg.keyfunc,
		ParserOptions: []jwt.ParserOption{
			jwt.WithIssuer(cfg.Issuer),
			// Accepts aud as either a string or an array (jwt v5 semantics)
			jwt.WithAudience(cfg.Audience),
			// Only RS256 is accepted; this rejects 'none' and HS256 tokens
			// https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			// Deliberately stricter than the old middleware: tokens without exp are rejected
			jwt.WithExpirationRequired(),
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			fmt.Println(err)
			http.Error(w, InvalidAccessToken, http.StatusUnauthorized)
		},
	})
	return mw.Handler(handler)
}

// keyfunc : Look up the public key for the token's 'kid' in the JWKS
func (cfg AuthConfig) keyfunc(token *jwt.Token) (interface{}, error) {
	cert, err := getPEMCertificate(cfg.JSONWebKeySet, token)
	if err != nil {
		return nil, errors.New("PEM Certificate failed")
	}

	result, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cert))
	if err != nil {
		return nil, errors.New("Failed to parse RSA public key from PEM certificate")
	}

	return result, nil
}

// https://support.quovadisglobal.com/kb/a37/what-is-pem-format.aspx
func getPEMCertificate(jwksURL string, token *jwt.Token) (string, error) {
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
		if token.Header["kid"] == jwks.Keys[k].Kid {
			if len(jwks.Keys[k].X5c) == 0 {
				continue
			}
			cert = "-----BEGIN CERTIFICATE-----\n" +
				jwks.Keys[k].X5c[0] +
				"\n-----END CERTIFICATE-----"
		}
	}

	if cert == "" {
		err := errors.New("Unable to find appropriate key")
		return cert, err
	}

	return cert, nil
}
