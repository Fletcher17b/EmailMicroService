package authmails

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type EmailVerificationRequestPayload struct {
	UserID          uuid.UUID `json:"user_id"`
	Email           string    `json:"email"`
	EventID         uuid.UUID `json:"event_id"`
	VerificationUrl string    `json:"verification_url"`
	ExpiresAt       time.Time `json:"expires_at"`
}

func BuildVerificationEmailMsg(from, to, link string) []byte {
	return fmt.Appendf(nil, `
From: %s
To: %s
Subject: Verify your email
MIME-Version: 1.0
Content-Type: text/html; charset=UTF-8

<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; border: 1px solid #e0e0e0; border-radius: 8px; }
        .header { font-size: 24px; font-weight: bold; color: #1a73e8; margin-bottom: 20px; }
        .button { display: inline-block; padding: 12px 24px; margin: 20px 0; color: #ffffff !important; background-color: #1a73e8; text-decoration: none; border-radius: 4px; font-weight: bold; }
        .footer { margin-top: 30px; font-size: 12px; color: #666666; border-top: 1px solid #eeeeee; padding-top: 10px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">Welcome aboard!</div>
        <p>Hi there,</p>
        <p>Thank you for Joining us. Please click the button below to verify your email address and activate your account:</p>

        <a href="%[3]s" class="button">Verify Email Address</a>

        <p>If the button doesn't work, copy and paste this link:</p>
        <p style="font-size: 12px; word-break: break-all;">
            <a href="%[3]s">%[3]s</a>
        </p>

        <div class="footer">
            <p>If you didn't create an account, you can safely ignore this email.</p>
            <p>&copy; Grillworks</p>
        </div>
    </div>
</body>
</html>`,
		from, to, link)
}
