package main

import (
	"fmt"
	"net/smtp"
	"time"
)

func main() {
	// Тестовое письмо
	from := "test@example.com"
	to := "random1@mydomain.com"
	subject := "Test Email"
	body := "This is a test email to verify SMTP server is working."

	// Формируем письмо
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", from, to, subject, body)

	// Отправляем письмо
	err := smtp.SendMail("localhost:25", nil, from, []string{to}, []byte(message))
	if err != nil {
		fmt.Printf("Error sending email: %v\n", err)
		return
	}

	fmt.Printf("Email sent successfully from %s to %s at %s\n", from, to, time.Now().Format("2006-01-02 15:04:05"))
}
