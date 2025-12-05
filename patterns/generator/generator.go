package main

import (
	"fmt"
)

/*
Gernerator function produces a stream of values and
sends them though a channel -> control data flow

[Generator function] -> [Channel] -> [Consumer]
*/

// countNum creates a generator that produces strings counting from 1
// the return value is receive-only channel
func countNum(str string) <-chan string {
	res := make(chan string)

	go func() {
		for i := 0; ; i++ {
			res <- fmt.Sprintf("%s count %d", str, i)
		}
	}()

	return res
}

func main() {
	nums := countNum("Steve")
	// for range will drain out all value in the channel
	for i := 0; i < 10; i++ {
		fmt.Println(<-nums)
	}
}
