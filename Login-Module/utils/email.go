package utils

import (
	"fmt"
	"net/smtp"

	"Login-Module/config"
)

func SendEmail(to, otp string) error {

	from := config.GetEnv("EMAIL_USER")
	password := config.GetEnv("EMAIL_PASS")

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	message := []byte(fmt.Sprintf(
		"Subject: Password Reset OTP\n\nYour OTP is: %s\nExpires in 5 minutes.",
		otp,
	))

	auth := smtp.PlainAuth("", from, password, smtpHost)

	return smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		from,
		[]string{to},
		message,
	)
}
