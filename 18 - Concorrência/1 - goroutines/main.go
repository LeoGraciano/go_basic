package main

import (
	"fmt"
	"time"
)

func main() {
	go writer("Olá Mundo!") // gorountine

	// se colocar essa também como go, mas não quer dizer que ele vai esperar as duas rodar. ele vai inciar as duas sem esperar acabar. pois o main fechou
	writer("Programando em GO!")

}

func writer(text string) {
	for {
		fmt.Println(text)
		time.Sleep(time.Second)
	}
}
