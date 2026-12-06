package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var waitGroup sync.WaitGroup

	waitGroup.Add(4)

	go func() {
		writer("Goroutine 1!")
		waitGroup.Done() // -1 do waitGroup.add
	}()

	go func() {
		writer("Goroutine 2!")
		waitGroup.Done() // -1 do waitGroup.add
	}()

	go func() {
		writer("Goroutine 3!")
		waitGroup.Done() // -1 do waitGroup.add
	}()

	go func() {
		writer("Goroutine 4!")
		waitGroup.Done() // -1 do waitGroup.add
	}()

	waitGroup.Wait() // 0

}

func writer(text string) {
	for i := 0; i < 5; i++ {
		fmt.Println(text)
		time.Sleep(time.Second)
	}
}
