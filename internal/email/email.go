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
	ProjectID      string
	SecretKey      string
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

	if SecretKey == "" {
		SecretKey = strings.TrimSpace(os.Getenv("SECRET_KEY"))
	}
	if SecretKey == "" {
		slog.Error("SECRET_KEY environment variable is not set!!!!!")
		isInvalid = true
	}

	if ProjectID == "" {
		ProjectID = strings.TrimSpace(os.Getenv("PROJECT_ID"))
	}
	if ProjectID == "" {
		slog.Error("PROJECT_ID environment variable is not set!!!!!")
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
	mime := "MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n"

	msg := []byte("From: " + EmailSender + "\r\n" +
		"To: " + strings.Join(recievers, ",") + "\r\n" +
		"Subject: " + subjectWithTimestamp + "\r\n" +
		mime +
		"\r\n" +
		createEmailBody(body, clientEmail))

	err := smtp.SendMail(
		"smtp.tem.scaleway.com:587",                                       // email sending address
		smtp.PlainAuth("", ProjectID, SecretKey, "smtp.tem.scaleway.com"), // auth
		EmailSender, recievers, // from -> to
		msg, // actual body of the message
	)

	if err != nil {
		return err
	}

	slog.Info("Email sent succesfully", "body", body, "sender", clientEmail)
	return nil
}
