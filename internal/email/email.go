package email

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/smtp"
	"os"
	"time"

	"github.com/sakuexe/taurudesign/internal/templates/email"
)

func createEmailBody(body string) string {
	buf := new(bytes.Buffer)
	_ = email.ContactEmail(body).Render(context.Background(), buf)

	return buf.String()
}

func SendEmail(subjectMsg, body string) error {
	// email sending related information
	recievers := []string{
		"16bitmustache@gmail.com",
	}
	sender := os.Getenv("EMAIL_SENDER")
	if sender == "" {
		return errors.New("EMAIL_SENDER environment variable not set")
	}
	passCode := os.Getenv("GMAIL_CODE")
	if passCode == "" {
		return errors.New("GMAIL_CODE environment variable not set")
	}

	timestamp := time.Now().Local().Format("02.01.2006 15:04")
	subjectWithTimestamp := fmt.Sprintf("%s - %s", subjectMsg, timestamp)

	// email content information
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	subject := fmt.Sprintf("Subject: %s\n", subjectWithTimestamp)
	msg := []byte(subject + mime + createEmailBody(body))

	err := smtp.SendMail(
		"smtp.gmail.com:587", // email sending address
		smtp.PlainAuth("", sender, passCode, "smtp.gmail.com"), // auth
		sender, recievers, // from -> to
		msg, // actual body of the message
	)

	if err != nil {
		return err
	}

	slog.Info("Email sent succesfully", "body", body)
	return nil
}
