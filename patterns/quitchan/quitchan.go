package main

import (
	"fmt"
	"math/rand"
	"time"
)

// The quit channel pattern allows graceful shutdown of goroutines
// by using a dedicated channel to signal
// when a goroutine should stop working.
func countNum(str string, quit chan string) <-chan string {
	res := make(chan string)

	go func() {
		for i := 0; ; i++ {
			select {
			case res <- fmt.Sprintf("%s count %d", str, i):
			case <-quit:
				quit <- "Exiting"
				return
			}
			time.Sleep(time.Duration(rand.Intn(1e3)) * time.Millisecond)
		}
	}()

	return res
}

func main() {
	quit := make(chan string)
	ch := countNum("Ryan", quit)
	for i := 5; i >= 0; i-- {
		fmt.Println(<-ch)
	}
	quit <- "bye"
	fmt.Println("The program is", <-quit)
}
