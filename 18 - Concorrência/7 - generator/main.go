package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Generator")

	channel := writer("Olá Mundo!")

	for range 10 {
		fmt.Println(<-channel)
	}

}

func writer(text string) <-chan string {
	channel := make(chan string)

	go func() {
		for {
			channel <- fmt.Sprintf("Valor Recebido: %s", text)
			time.Sleep(time.Millisecond * 500)
		}
	}()

	return channel
}
