package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Channel com select")

	channel1, channel2 := make(chan string), make(chan string) // canal do buffer é definido no make. e só tem capacidade de comporta o numero limite.

	go func() {
		for {
			time.Sleep(time.Millisecond * 500)
			channel1 <- "Canal 1"

		}
	}()

	go func() {
		for {
			time.Sleep(time.Second * 2)
			channel2 <- "Canal 2"

		}
	}()

	for {
		select {
		case mensagemChannel1 := <-channel1:
			fmt.Println(mensagemChannel1)

		case mensagemChannel2 := <-channel2:
			fmt.Println(mensagemChannel2)
		}
	}

}
