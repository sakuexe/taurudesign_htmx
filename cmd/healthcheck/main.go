package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/email"
	"github.com/sakuexe/taurudesign/internal/handlers"
	emailTemplates "github.com/sakuexe/taurudesign/internal/templates/email"
)

func main() {
	if err := setupJSONLogger(); err != nil {
		slog.Error("failed to set up logger", "error", err.Error())
		return
	}

	healthCheckUrl := fmt.Sprintf("%s/%s", business.WebsiteUrl, "check-health")
	_, isDev := os.LookupEnv("DEVELOPMENT")
	if isDev {
		healthCheckUrl = fmt.Sprintf("%s/%s", "http://localhost:8080", "check-health")
	}
	resp, err := http.Get(healthCheckUrl)
	if err != nil {
		slog.Error("Could not do a GET request to health check endpoint", "error", err.Error(), "url", healthCheckUrl)
	}
	defer resp.Body.Close()

	// no problems
	if resp.StatusCode == http.StatusOK {
		slog.Info("Health check completed with no errors")
		return
	}

	failedUrls := resp.Header.Get(handlers.FailedUrlsHeader)
	slog.Warn("Health check completed with errors",
		"status", resp.Status,
		"failedUrls", failedUrls,
	)

	err = sendNotificationEmail(&emailTemplates.HealthCheckBody{
		Heading:    "Ongelma Taurudesign sivustolla",
		FailedUrls: strings.Split(failedUrls, ","),
	})

	if err != nil {
		slog.Error("Notification email could not be sent", "error", err.Error())
		return
	}
}

func sendNotificationEmail(body *emailTemplates.HealthCheckBody) error {
	// email sending related information
	recievers := strings.Split(email.EmailRecievers, " ")

	timestamp := business.ConvertToFinnishTime(time.Now()).Format(business.TimeFormat)
	subjectWithTimestamp := fmt.Sprintf("%s - %s", "Ongelma Taurudesign sivustolla", timestamp)

	// email content information
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	subject := fmt.Sprintf("Subject: %s\n", subjectWithTimestamp)
	msg := []byte(subject + mime + createEmailBody(body))

	err := smtp.SendMail(
		"smtp.gmail.com:587", // email sending address
		smtp.PlainAuth("", email.EmailSender, email.SecretKey, "smtp.gmail.com"), // auth
		email.EmailSender, recievers, // from -> to
		msg, // actual body of the message
	)

	if err != nil {
		return err
	}

	slog.Info("Email sent succesfully", "to", email.EmailRecievers)
	return nil
}

func createEmailBody(body *emailTemplates.HealthCheckBody) string {
	buf := new(bytes.Buffer)
	_ = emailTemplates.HealthCheck(body).Render(context.Background(), buf)

	return buf.String()
}
