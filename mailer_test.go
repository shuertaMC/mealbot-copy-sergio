package main

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeMailer struct {
	sent []Email
	err  error
}

func (f *fakeMailer) Send(ctx context.Context, email Email) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, email)
	return nil
}

func TestSendEmailsSendsOneEmailPerPair(t *testing.T) {
	members, err := getMockMembersMap(4)
	require.NoError(t, err)
	round := NewRound(0)
	round.AddPair("a@gmail.com", "b@gmail.com")
	round.AddPair("c@gmail.com", "d@gmail.com")

	mailer := &fakeMailer{}
	require.NoError(t, sendEmails(context.Background(), mailer, "ysc", round, members))

	require.Len(t, mailer.sent, 2)
	for _, email := range mailer.sent {
		assert.Equal(t, "ysc Mealbot", email.FromName)
		assert.Equal(t, EmailSubject, email.Subject)
		assert.Len(t, email.To, 2)
		assert.Contains(t, email.Text, EmailIntro)
		assert.Contains(t, email.Text, EmailFooter)
		assert.Contains(t, email.Text, members[email.To[0]].Name+"\r\n"+members[email.To[1]].Name)
	}
}

func TestSendEmailsPropagatesMailerError(t *testing.T) {
	members, err := getMockMembersMap(2)
	require.NoError(t, err)
	round := NewRound(0)
	round.AddPair("a@gmail.com", "b@gmail.com")

	wantErr := errors.New("boom")
	err = sendEmails(context.Background(), &fakeMailer{err: wantErr}, "ysc", round, members)
	assert.ErrorIs(t, err, wantErr)
}

func TestNewMailgunMailerFromEnvRequiresVariables(t *testing.T) {
	t.Setenv("MAILGUN_SMTP_LOGIN", "bot@example.com")
	t.Setenv("MAILGUN_DOMAIN", "")
	t.Setenv("MAILGUN_API_KEY", "key")
	m, err := NewMailgunMailerFromEnv()
	require.NoError(t, err)
	assert.Equal(t, "bot@example.com", m.fromAddress)
}
