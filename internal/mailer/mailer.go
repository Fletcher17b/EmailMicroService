package mailer

import (
	"emailservice/internal/config"
	"emailservice/internal/data/authmails"
	"fmt"
	"net/smtp"
	"time"
)

type Mailer interface {
	SendVerificationEmail(to string, token string) error
}

func SendVerificationEmail(
	m *config.SMTPMailer,
	EmailPayload authmails.EmailVerificationRequestPayload,
) error {

	msg := authmails.BuildVerificationEmailMsg(
		m.From,
		EmailPayload.Email,
		EmailPayload.VerificationUrl,
	)

	auth := smtp.PlainAuth("", m.Username, m.Password, m.Host)
	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)

	return smtp.SendMail(addr, auth, m.Username, []string{EmailPayload.Email}, msg)
}

func SendVerificationEmailTest(
	m *config.SMTPMailer,
	EmailPayload authmails.EmailVerificationRequestPayload,
) error {
	time.Sleep(300 * time.Millisecond)
	return nil
}
