package main

import (
	"fmt"
	"strconv"
)

const (
	defaultPort   = "8080"
	defaultDBUser = "postgres"
	defaultDBName = "mealbot"
)

// MailgunConfig : Mailgun settings read from the environment
type MailgunConfig struct {
	Domain    string
	APIKey    string
	SMTPLogin string
}

// Config : Typed application configuration loaded from environment variables
type Config struct {
	Port        string
	DatabaseURL string
	DBUser      string
	DBName      string
	JWTSecret   string
	Mailgun     MailgunConfig
}

// LoadConfig : Build a Config using the given lookup function (e.g. os.Getenv)
func LoadConfig(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}

	cfg := Config{
		Port:        get("PORT", defaultPort),
		DatabaseURL: getenv("DATABASE_URL"),
		DBUser:      get("DB_USER", defaultDBUser),
		DBName:      get("DB_NAME", defaultDBName),
		JWTSecret:   getenv("JWT_SECRET"),
		Mailgun: MailgunConfig{
			Domain:    getenv("MAILGUN_DOMAIN"),
			APIKey:    getenv("MAILGUN_API_KEY"),
			SMTPLogin: getenv("MAILGUN_SMTP_LOGIN"),
		},
	}

	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q", cfg.Port)
	}

	return cfg, nil
}
