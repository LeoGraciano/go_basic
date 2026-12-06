package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Multiplexador, juntar 2 canains")

	channel := multiplexar(writer("Olá Mundo!"), writer("Programando em Go!"))

	for i := 0; i < 10; i++ {
		fmt.Println(<-channel)
	}

}

func multiplexar(channelIn1, channelIn2 <-chan string) <-chan string {
	channelOut := make(chan string)

	go func() {
		for {
			select {
			case mensage := <-channelIn1:
				channelOut <- mensage
			case mensage := <-channelIn2:
				channelOut <- mensage
			}
		}
	}()

	return channelOut
}

func writer(text string) <-chan string {
	channel := make(chan string)

	go func() {
		for {
			channel <- fmt.Sprintf("Valor recebido: %s", text)
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(2000)))
		}
	}()

	return channel
}
