package main

import "testing"

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			env:  map[string]string{},
			want: Config{Port: "8080", DBUser: "postgres", DBName: "mealbot"},
		},
		{
			name: "all values",
			env: map[string]string{
				"PORT":               "9000",
				"DATABASE_URL":       "postgres://u@h/d",
				"DB_USER":            "me",
				"DB_NAME":            "db",
				"JWT_SECRET":         "s3cret",
				"MAILGUN_DOMAIN":     "mg.example.com",
				"MAILGUN_API_KEY":    "key",
				"MAILGUN_SMTP_LOGIN": "bot@example.com",
			},
			want: Config{
				Port:        "9000",
				DatabaseURL: "postgres://u@h/d",
				DBUser:      "me",
				DBName:      "db",
				JWTSecret:   "s3cret",
				Mailgun:     MailgunConfig{Domain: "mg.example.com", APIKey: "key", SMTPLogin: "bot@example.com"},
			},
		},
		{name: "non-numeric port", env: map[string]string{"PORT": "abc"}, wantErr: true},
		{name: "port out of range", env: map[string]string{"PORT": "70000"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadConfig(func(k string) string { return tt.env[k] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
