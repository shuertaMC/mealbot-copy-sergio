// Package config loads Mealbot's runtime settings from environment variables.
//
// Every setting has a default equal to the value that was previously hardcoded, so running with an empty
// environment behaves exactly as before. See .env.example and the README for the full list of variables.
package config

import (
	"os"
	"strings"
)

// Environment variable names
const (
	EnvDBUser = "DB_USER"
	EnvDBName = "DB_NAME"
	// EnvDatabaseURL : Full database URL; set by Heroku when deployed. Takes precedence over DB_USER/DB_NAME.
	EnvDatabaseURL = "DATABASE_URL"

	EnvAuth0Issuer   = "AUTH0_ISSUER"
	EnvAuth0Audience = "AUTH0_AUDIENCE"
	EnvAuth0JWKSURL  = "AUTH0_JWKS_URL"

	// EnvCORSAllowedOrigins : Comma-separated origins. Empty (default) or "*" reflects the request's Origin header.
	EnvCORSAllowedOrigins = "CORS_ALLOWED_ORIGINS"
	EnvCORSAllowedHeaders = "CORS_ALLOWED_HEADERS"
	EnvCORSAllowedMethods = "CORS_ALLOWED_METHODS"

	EnvMailgunSMTPLogin = "MAILGUN_SMTP_LOGIN"
	EnvMailgunDomain    = "MAILGUN_DOMAIN"
	EnvMailgunAPIKey    = "MAILGUN_API_KEY"
)

// Defaults, equal to the values that used to be hardcoded
const (
	DefaultDBUser = "johnamadeodaniswara"
	DefaultDBName = "mealbot"

	DefaultAuth0Issuer   = "https://mealbot.auth0.com/"
	DefaultAuth0Audience = "https://mealbot-2.herokuapp.com/"
	DefaultAuth0JWKSURL  = "https://mealbot.auth0.com/.well-known/jwks.json"

	// DefaultCORSAllowedHeaders : https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Access-Control-Allow-Headers
	DefaultCORSAllowedHeaders = "Authorization, Content-Type, Origin, Accept, token"
	DefaultCORSAllowedMethods = "GET, POST, DELETE"
)

// Database : Postgres connection settings
type Database struct {
	User string
	Name string
	// URL : Value of DATABASE_URL; empty if not set
	URL string
}

// Auth0 : Settings for validating Auth0-issued JSON Web Tokens
type Auth0 struct {
	// Issuer : Required value of the 'iss' claim
	Issuer string
	// Audience : Required value of the 'aud' claim
	Audience string
	// JWKSURL : Location of the JSON Web Key Set holding the public signing keys
	JWKSURL string
}

// CORS : Cross-origin resource sharing policy
type CORS struct {
	// AllowedOrigins : Origins allowed to call the API. Empty means any origin (the request's Origin is reflected).
	AllowedOrigins []string
	// AllowedHeaders : Value of Access-Control-Allow-Headers
	AllowedHeaders string
	// AllowedMethods : Value of Access-Control-Allow-Methods
	AllowedMethods string
}

// Mailgun : Credentials for sending email
type Mailgun struct {
	// SMTPLogin : Address emails are sent from
	SMTPLogin string
	Domain    string
	APIKey    string
	// Missing : Names of the MAILGUN_* variables that are not set (there are no defaults for secrets)
	Missing []string
}

// Config : All externalized settings
type Config struct {
	DB      Database
	Auth0   Auth0
	CORS    CORS
	Mailgun Mailgun
}

// Load : Read the configuration from the process environment
func Load() Config {
	return LoadFrom(os.LookupEnv)
}

// LoadFrom : Read the configuration using the given lookup function (same contract as os.LookupEnv)
func LoadFrom(lookup func(string) (string, bool)) Config {
	get := func(key, def string) string {
		if v, ok := lookup(key); ok && v != "" {
			return v
		}
		return def
	}

	cfg := Config{
		DB: Database{
			User: get(EnvDBUser, DefaultDBUser),
			Name: get(EnvDBName, DefaultDBName),
			URL:  get(EnvDatabaseURL, ""),
		},
		Auth0: Auth0{
			Issuer:   get(EnvAuth0Issuer, DefaultAuth0Issuer),
			Audience: get(EnvAuth0Audience, DefaultAuth0Audience),
			JWKSURL:  get(EnvAuth0JWKSURL, DefaultAuth0JWKSURL),
		},
		CORS: CORS{
			AllowedOrigins: splitList(get(EnvCORSAllowedOrigins, "")),
			AllowedHeaders: get(EnvCORSAllowedHeaders, DefaultCORSAllowedHeaders),
			AllowedMethods: get(EnvCORSAllowedMethods, DefaultCORSAllowedMethods),
		},
	}

	// Mailgun values may legitimately be empty strings; only unset variables are reported missing
	for _, f := range []struct {
		env string
		dst *string
	}{
		{EnvMailgunSMTPLogin, &cfg.Mailgun.SMTPLogin},
		{EnvMailgunDomain, &cfg.Mailgun.Domain},
		{EnvMailgunAPIKey, &cfg.Mailgun.APIKey},
	} {
		v, ok := lookup(f.env)
		if !ok {
			cfg.Mailgun.Missing = append(cfg.Mailgun.Missing, f.env)
			continue
		}
		*f.dst = v
	}

	return cfg
}

// AllowsOrigin : True if the CORS policy allows origin. With no configured origins (or "*"), every origin is allowed.
func (c CORS) AllowsOrigin(origin string) bool {
	if len(c.AllowedOrigins) == 0 {
		return true
	}
	for _, allowed := range c.AllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
