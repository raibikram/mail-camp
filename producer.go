package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func loadRecipient(filePath string, ch chan Recipient) error {
	defer close(ch) // Ensure the channel is closed when the function exits
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	// Good practice: Ensure the file is closed when the function exits
	defer f.Close()

	r := csv.NewReader(f)

	// FIX: Use := instead of = since 'records' hasn't been defined yet
	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	f.Close()
	for _, record := range records[1:] {
		// Basic bounds check to prevent runtime panics if a row is malformed
		if len(record) >= 2 {

			fmt.Println(record)
			ch <- Recipient{
				Name:  record[0],
				Email: record[1],
			}
			// send -> consumer -> channels
		}
	}

	return nil
}
