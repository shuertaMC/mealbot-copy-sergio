package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func mapLookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestDefaultsMatchPreviousHardcodedValues(t *testing.T) {
	cfg := LoadFrom(mapLookup(nil))
	assert.Equal(t, "johnamadeodaniswara", cfg.DB.User)
	assert.Equal(t, "mealbot", cfg.DB.Name)
	assert.Equal(t, "", cfg.DB.URL)
	assert.Equal(t, "https://mealbot.auth0.com/", cfg.Auth0.Issuer)
	assert.Equal(t, "https://mealbot-2.herokuapp.com/", cfg.Auth0.Audience)
	assert.Equal(t, "https://mealbot.auth0.com/.well-known/jwks.json", cfg.Auth0.JWKSURL)
	assert.Equal(t, "Authorization, Content-Type, Origin, Accept, token", cfg.CORS.AllowedHeaders)
	assert.Equal(t, "GET, POST, DELETE", cfg.CORS.AllowedMethods)
	assert.Empty(t, cfg.CORS.AllowedOrigins)
	assert.True(t, cfg.CORS.AllowsOrigin("http://anything"))
	assert.Equal(t, []string{EnvMailgunSMTPLogin, EnvMailgunDomain, EnvMailgunAPIKey}, cfg.Mailgun.Missing)
}

func TestOverrides(t *testing.T) {
	cfg := LoadFrom(mapLookup(map[string]string{
		EnvDBUser:             "u",
		EnvDBName:             "d",
		EnvDatabaseURL:        "postgres://x",
		EnvAuth0Issuer:        "iss",
		EnvAuth0Audience:      "aud",
		EnvAuth0JWKSURL:       "http://jwks",
		EnvCORSAllowedOrigins: "http://a, http://b",
		EnvCORSAllowedHeaders: "X-A",
		EnvCORSAllowedMethods: "GET",
		EnvMailgunSMTPLogin:   "bot@example.com",
		EnvMailgunDomain:      "",
		EnvMailgunAPIKey:      "key",
	}))
	assert.Equal(t, Database{User: "u", Name: "d", URL: "postgres://x"}, cfg.DB)
	assert.Equal(t, Auth0{Issuer: "iss", Audience: "aud", JWKSURL: "http://jwks"}, cfg.Auth0)
	assert.Equal(t, []string{"http://a", "http://b"}, cfg.CORS.AllowedOrigins)
	assert.True(t, cfg.CORS.AllowsOrigin("http://b"))
	assert.False(t, cfg.CORS.AllowsOrigin("http://c"))
	assert.Equal(t, "X-A", cfg.CORS.AllowedHeaders)
	assert.Empty(t, cfg.Mailgun.Missing)
	assert.Equal(t, "bot@example.com", cfg.Mailgun.SMTPLogin)
}
