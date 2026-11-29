package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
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

// CustomJWTMiddleware : HTTP Handler w/ authentication capabilities
type CustomJWTMiddleware struct {
	ValidationKeyGetter jwt.Keyfunc
	SigningMethod       jwt.SigningMethod
}

// Handler : Start HTTP server if JWT is valid; else return
func (mw *CustomJWTMiddleware) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := mw.CheckJWT(w, r)
		if err != nil {
			fmt.Println(err)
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
		return errors.New("No authorization header")
	}

	authStr := strings.Split(authHeader, " ")
	if len(authStr) != 2 || strings.ToLower(authStr[0]) != "bearer" {
		return errors.New("Authorization header format must be Bearer {token}")
	}

	token := authStr[1]
	parsedToken, err := jwt.Parse(
		token,
		mw.ValidationKeyGetter,
		jwt.WithValidMethods([]string{mw.SigningMethod.Alg()}),
	)
	if err != nil {
		return err
	}

	if !parsedToken.Valid {
		return errors.New("Token is invalid")
	}

	if mw.SigningMethod.Alg() != parsedToken.Header["alg"] {
		return errors.New("Token must use 'alg' signing method")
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
	mw := &CustomJWTMiddleware{
		ValidationKeyGetter: newValidationKeyGetter(getPEMCertificate),

		// When set, the middleware verifies that tokens are signed with the specific signing algorithm
		// If the signing method is not constant the ValidationKeyGetter callback can be used to implement additional checks
		// Important to avoid security issues described here: https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/
		SigningMethod: jwt.SigningMethodRS256,
	}

	return mw.Handler(handler)
}

// newValidationKeyGetter : Build a jwt.Keyfunc that checks the audience and issuer claims, then
// resolves the RSA public key for the token using getCert (injectable for testing)
func newValidationKeyGetter(getCert func(*jwt.Token) (string, error)) jwt.Keyfunc {
	return func(token *jwt.Token) (interface{}, error) {
		if err := verifyAudience(token.Claims, Audience); err != nil {
			return nil, errors.New("Invalid audience")
		}

		if err := verifyIssuer(token.Claims, Issuer); err != nil {
			return nil, errors.New("Invalid issuer")
		}

		cert, err := getCert(token)
		if err != nil {
			return nil, errors.New("PEM Certificate failed")
		}

		result, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cert))
		if err != nil {
			return nil, errors.New("Failed to parse RSA public key from PEM certificate")
		}

		return result, nil
	}
}

// https://support.quovadisglobal.com/kb/a37/what-is-pem-format.aspx
func getPEMCertificate(token *jwt.Token) (string, error) {
	cert := ""

	resp, err := http.Get(JSONWebKeySet)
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

func verifyAudience(tokenClaims jwt.Claims, audience string) error {
	// Origin only accepted aud as a JSON array; GetAudience() would also
	// normalize a plain string, so inspect the raw claim instead.
	claimsMap, ok := tokenClaims.(jwt.MapClaims)
	if !ok {
		return errors.New("No audience claim")
	}

	var aud []string
	switch v := claimsMap["aud"].(type) {
	case []interface{}: // shape produced by JSON decoding
		for _, item := range v {
			if s, ok := item.(string); ok {
				aud = append(aud, s)
			}
		}
	case []string: // in-process construction (tests)
		aud = v
	}
	if len(aud) == 0 {
		return errors.New("No audience claim")
	}

	for _, item := range aud {
		if item == audience {
			return nil
		}
	}

	return errors.New("Invalid audience")
}

func verifyIssuer(tokenClaims jwt.Claims, issuer string) error {
	iss, err := tokenClaims.GetIssuer()
	if err != nil || iss != issuer {
		return errors.New("Invalid issuer")
	}

	return nil
}
