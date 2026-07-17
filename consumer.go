package main

import (
	"fmt"
	"net/smtp"
	"sync"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done() // Ensure that Done is called when the function exits
	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"
		formattedMsg := fmt.Sprintf("To: %s\r\nSubject: Test Email\r\n\r\nHello %s,\nThis is a test email.\n", recipient.Email, recipient.Name, "Just a test email from the Go email sender.")
		msg := []byte(formattedMsg)
		err := smtp.SendMail(smtpHost+":"+smtpPort, nil, "raibikram836@gmail.com", []string{recipient.Email}, msg)
		if err != nil {
			fmt.Println("Error sending email to", recipient.Email, ":", err)
		} else {
			fmt.Println(id, "Email sent to", recipient.Email)
		}
	}
}
