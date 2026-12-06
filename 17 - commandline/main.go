package main

import (
	"commandline/app"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Ponto de partida")

	aplication := app.Generate()
	err := aplication.Run(os.Args)

	if err != nil {
		log.Fatal(err)
	}

}
