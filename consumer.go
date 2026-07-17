package main

import (
	"fmt"
	"sync"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done() // Ensure that Done is called when the function exits
	for recipient := range ch {
		fmt.Println(id, recipient)

	}
}
