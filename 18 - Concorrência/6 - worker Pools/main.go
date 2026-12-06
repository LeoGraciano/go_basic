package main

import (
	"fmt"
)

func main() {
	fmt.Println("Channel com worker pools")

	capacity := 45

	tasks := make(chan int, capacity)
	results := make(chan int, capacity)

	go worker(tasks, results)
	go worker(tasks, results)
	go worker(tasks, results)

	for number := range capacity {
		tasks <- number
	}
	close(tasks)

	for result := range results {
		fmt.Println(result)
	}

}

func worker(tasks <-chan int, results chan<- int) {
	defer close(results)

	for number := range tasks {
		results <- fibonacci(number)
	}

}

func fibonacci(posição int) int {
	if posição <= 1 {
		return posição
	}
	return fibonacci(posição-2) + fibonacci(posição-1)
}
