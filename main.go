package main

import (
	"bytes"
	"html/template"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	recipientChannel := make(chan Recipient)           //unbuffered channel
	go loadRecipient("./emails.csv", recipientChannel) // producer

	// go routine: anonymous function that runs concurrently with the main function
	// go func() {
	// 	emailWorker(1, recipientChannel)
	// }()

	var wg sync.WaitGroup
	workerCount := 5
	for i := 1; i < workerCount; i++ {
		wg.Add(1) // Increment the WaitGroup counter for each worker
		go emailWorker(i, recipientChannel, &wg)
	}
	wg.Wait() // Wait for all workers to finish
}

func executeEmailTemplate(r Recipient) (string, error) {
	tmpl, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, r)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
