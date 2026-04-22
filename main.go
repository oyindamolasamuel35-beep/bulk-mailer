package main

import (
	"fmt"
	"log"
	"net/smtp"
)

// Email configuration
var (
	from     = "your_email@gmail.com"
	password = "your_app_password"
	smtpHost = "smtp.gmail.com"
	smtpPort = "587"
)

// List of recipients
var recipients = []string{
	"email1@example.com",
	"email2@example.com",
	"email3@example.com",
}

// Email content
func buildMessage(to string) []byte {
	subject := "Subject: 🚀 Tech Quiz Launch\n"
	body := fmt.Sprintf("Hello,\n\nWe are excited to invite you to our Tech Quiz!\n\nVisit the portal now.\n\nBest regards,\nYour Team")

	message := []byte(subject + "\n" + body)
	return message
}

func sendEmail(to string) {
	auth := smtp.PlainAuth("", from, password, smtpHost)

	msg := buildMessage(to)

	err := smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		from,
		[]string{to},
		msg,
	)

	if err != nil {
		log.Printf("❌ Failed to send to %s: %v\n", to, err)
		return
	}

	log.Printf("✅ Email sent to %s\n", to)
}

func main() {
	fmt.Println("Starting bulk email sender...")

	for _, recipient := range recipients {
		sendEmail(recipient)
	}

	fmt.Println("All emails processed.")
}