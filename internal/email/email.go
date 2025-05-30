package email

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/sakuexe/taurudesign/internal/templates/email"
)

var (
	emailRecievers = os.Getenv("EMAIL_RECIEVERS")
	emailSender    = os.Getenv("EMAIL_SENDER")
	passCode       = os.Getenv("GMAIL_CODE")
)

// makes sure that when the program starts the needed env variables are set
func init() {
	isInvalid := false

	if emailSender == "" {
		slog.Error("EMAIL_SENDER environment variable is not set!!!!!")
		isInvalid = true;
	}
	if passCode == "" {
		slog.Error("GMAIL_CODE environment variable is not set!!!!!")
		isInvalid = true;
	}
	if emailRecievers == "" {
		slog.Error("EMAIL_RECIEVERS environment variable is not set!!!!!")
		isInvalid = true;
	}
	if isInvalid {
		panic("email settings were not valid, quitting...")
	}
}

func createEmailBody(body, clientEmail string) string {
	buf := new(bytes.Buffer)
	_ = email.ContactEmail(body, clientEmail).Render(context.Background(), buf)

	return buf.String()
}

func SendEmail(subjectMsg, body, clientEmail string) error {
	// email sending related information
	recievers := strings.Split(emailRecievers, " ")

	timestamp := time.Now().Local().Format("02.01.2006 15:04")
	subjectWithTimestamp := fmt.Sprintf("%s - %s", subjectMsg, timestamp)

	// email content information
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	subject := fmt.Sprintf("Subject: %s\n", subjectWithTimestamp)
	msg := []byte(subject + mime + createEmailBody(body, clientEmail))

	err := smtp.SendMail(
		"smtp.gmail.com:587", // email sending address
		smtp.PlainAuth("", emailSender, passCode, "smtp.gmail.com"), // auth
		emailSender, recievers, // from -> to
		msg, // actual body of the message
	)

	if err != nil {
		return err
	}

	slog.Info("Email sent succesfully", "body", body, "sender", clientEmail)
	return nil
}
