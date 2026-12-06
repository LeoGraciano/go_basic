package main

import "fmt"

func main() {
	fmt.Println("Channel com buffer")

	channel := make(chan string, 2) // canal do buffer é definido no make. e só tem capacidade de comporta o numero limite.

	channel <- "Olá maundo!"
	channel <- "Programando em GO!"

	for mensage := range channel {
		fmt.Println(mensage)
	}

}
