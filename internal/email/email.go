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

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/templates/email"
)

var (
	EmailRecievers string
	EmailSender    string
	PassCode       string
)

// makes sure that when the program starts the needed env variables are set
func init() {
	isInvalid := false

	if EmailSender == "" {
		EmailSender = strings.TrimSpace(os.Getenv("EMAIL_SENDER"))
	}
	if EmailSender == "" {
		slog.Error("EMAIL_SENDER environment variable is not set!!!!!")
		isInvalid = true
	}

	if EmailRecievers == "" {
		EmailRecievers = strings.TrimSpace(os.Getenv("EMAIL_RECIEVERS"))
	}
	if EmailRecievers == "" {
		slog.Error("EMAIL_RECIEVERS environment variable is not set!!!!!")
		isInvalid = true
	}

	if PassCode == "" {
		PassCode = strings.TrimSpace(os.Getenv("GMAIL_CODE"))
	}
	if PassCode == "" {
		slog.Error("GMAIL_CODE environment variable is not set!!!!!")
		isInvalid = true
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
	recievers := strings.Split(EmailRecievers, " ")

	timestamp := business.ConvertToFinnishTime(time.Now()).Format(business.TimeFormat)
	subjectWithTimestamp := fmt.Sprintf("%s - %s", subjectMsg, timestamp)

	// email content information
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	subject := fmt.Sprintf("Subject: %s\n", subjectWithTimestamp)
	msg := []byte(subject + mime + createEmailBody(body, clientEmail))

	err := smtp.SendMail(
		"smtp.gmail.com:587", // email sending address
		smtp.PlainAuth("", EmailSender, PassCode, "smtp.gmail.com"), // auth
		EmailSender, recievers, // from -> to
		msg, // actual body of the message
	)

	if err != nil {
		return err
	}

	slog.Info("Email sent succesfully", "body", body, "sender", clientEmail)
	return nil
}
