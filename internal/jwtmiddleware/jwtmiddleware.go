// Package jwtmiddleware validates JWT bearer tokens on incoming HTTP requests.
//
// It is derived from github.com/auth0/go-jwt-middleware (MIT, see LICENSE in
// this directory) and adapted to github.com/golang-jwt/jwt/v5.
package jwtmiddleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ErrorHandler is called whenever a request fails authentication.
type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)

// Options configures the middleware.
type Options struct {
	// Keyfunc returns the key used to verify the token signature. Required.
	Keyfunc jwt.Keyfunc
	// ParserOptions are passed to the JWT parser, e.g. jwt.WithIssuer,
	// jwt.WithAudience and jwt.WithValidMethods.
	ParserOptions []jwt.ParserOption
	// ErrorHandler is called on failure. Default: respond 401 with the error.
	ErrorHandler ErrorHandler
	// EnableAuthOnOptions forces authentication on CORS preflight (OPTIONS)
	// requests. Default: false, preflights are passed through.
	EnableAuthOnOptions bool
}

// JWTMiddleware is an HTTP middleware that requires a valid JWT.
type JWTMiddleware struct {
	options Options
	parser  *jwt.Parser
}

// OnError is the default ErrorHandler.
func OnError(w http.ResponseWriter, r *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusUnauthorized)
}

// New constructs a JWTMiddleware.
func New(options Options) *JWTMiddleware {
	if options.ErrorHandler == nil {
		options.ErrorHandler = OnError
	}
	return &JWTMiddleware{
		options: options,
		parser:  jwt.NewParser(options.ParserOptions...),
	}
}

// Handler wraps h so it only runs for requests carrying a valid token.
func (m *JWTMiddleware) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := m.CheckJWT(r); err != nil {
			m.options.ErrorHandler(w, r, err)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// CheckJWT validates the bearer token of r, returning an error if it is
// missing or invalid.
func (m *JWTMiddleware) CheckJWT(r *http.Request) error {
	if r.Method == http.MethodOptions && !m.options.EnableAuthOnOptions {
		return nil
	}

	tokenString, err := FromAuthHeader(r)
	if err != nil {
		return err
	}
	if tokenString == "" {
		return errors.New("Required authorization token not found")
	}

	token, err := m.parser.Parse(tokenString, m.options.Keyfunc)
	if err != nil {
		return err
	}
	if !token.Valid {
		return errors.New("Token is invalid")
	}
	return nil
}

// FromAuthHeader extracts the token from an "Authorization: Bearer {token}"
// header. It returns an empty string, and no error, if the header is absent.
func FromAuthHeader(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", nil
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", errors.New("Authorization header format must be Bearer {token}")
	}
	return parts[1], nil
}
