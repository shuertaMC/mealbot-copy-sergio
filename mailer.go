package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/mailgun/mailgun-go/v4"
)

// Email : A plain-text email sent by Mealbot to a group of recipients
type Email struct {
	// FromName : Display name of the sender, e.g. "ysc Mealbot"
	FromName string
	Subject  string
	Text     string
	To       []string
}

// Mailer : Sends emails; abstracted so that tests do not send real mail
type Mailer interface {
	Send(ctx context.Context, email Email) error
}

// MailgunMailer : Mailer implementation backed by the Mailgun API
type MailgunMailer struct {
	client      mailgun.Mailgun
	fromAddress string
}

// NewMailgunMailer : Create a Mailgun mailer that sends from the given address
func NewMailgunMailer(domain string, apiKey string, fromAddress string) *MailgunMailer {
	return &MailgunMailer{
		client:      mailgun.NewMailgun(domain, apiKey),
		fromAddress: fromAddress,
	}
}

// NewMailgunMailerFromEnv : Create a Mailgun mailer configured by the MAILGUN_* environment variables
func NewMailgunMailerFromEnv() (*MailgunMailer, error) {
	smtpAddress, ok := os.LookupEnv("MAILGUN_SMTP_LOGIN")
	if !ok {
		return nil, errors.New("environment variable MAILGUN_SMTP_LOGIN not set")
	}
	domain, ok := os.LookupEnv("MAILGUN_DOMAIN")
	if !ok {
		return nil, errors.New("environment variable MAILGUN_DOMAIN not set")
	}
	apiKey, ok := os.LookupEnv("MAILGUN_API_KEY")
	if !ok {
		return nil, errors.New("environment variable MAILGUN_API_KEY not set")
	}

	return NewMailgunMailer(domain, apiKey, smtpAddress), nil
}

// Send : Queue the email on Mailgun
func (m *MailgunMailer) Send(ctx context.Context, email Email) error {
	from := fmt.Sprintf("%s <%s>", email.FromName, m.fromAddress)
	message := m.client.NewMessage(from, email.Subject, email.Text, email.To...)

	_, _, err := m.client.Send(ctx, message)
	return err
}
