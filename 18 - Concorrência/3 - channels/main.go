package main

import (
	"fmt"
	"time"
)

func main() {
	channel := make(chan string)
	go writer("Olá Mundo!", channel)

	fmt.Println("Deposi das função writer começar a ser executada")

	// for {
	// 	mensage, open := <-channel
	// 	if !open {
	// 		break
	// 	}
	// 	fmt.Println(mensage)
	// }
	//
	for mensage := range channel {
		fmt.Println(mensage)
	}
	fmt.Println("Fim do Programa")

}

func writer(text string, channel chan string) {
	for i := 0; i < 5; i++ {
		channel <- text
		time.Sleep(time.Second)
	}
	close(channel)
}
