package main

import (
	"encoding/csv"
	"fmt"
	"net/smtp"
	"os"
	"sync"
	"time"
)

func addToDLQ(recipient Recipient, errMsg string) {
	f, err := os.OpenFile("dlq.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening dlq.csv:", err)
		return
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	writer.Write([]string{recipient.Name, recipient.Email, errMsg})
}

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done() // Ensure that Done is called when the function exits
	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"
		// formattedMsg := fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", recipient.Email, "Hello, "+recipient.Name, "Just a test email from the Go email sender.")
		// msg := []byte(formattedMsg)

		msg, err := executeEmailTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker %d: Error executing email template for %s: %v\n", id, recipient.Email, err)
			addToDLQ(recipient, err.Error())
			continue // Skip sending email if template execution fails
		}
		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "raibikram836@gmail.com", []string{recipient.Email}, []byte(msg))
		if err != nil {
			fmt.Printf("Worker %d: Error sending email to %s: %v\n", id, recipient.Email, err)
			addToDLQ(recipient, err.Error())
			continue
		}
		time.Sleep(50 * time.Millisecond) // Simulate some processing time
		fmt.Println(id, "Email sent to", recipient.Email)

	}
}
