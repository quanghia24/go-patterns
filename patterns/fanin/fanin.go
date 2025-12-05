package main

import (
	"fmt"
	"time"
)

/*
The fanIn pattern combines multiple input channels into a single output channel,
allowing to merge data streams from multiple sources into one unified stream.

fanIn function below spawns n goroutines to reads the value from n channels
using ... to take unknown amount of parameter => n channels
then it sends to value to result channel( `c` channel)
*/
func fanIn(cs ...<-chan string) <-chan string {
	c := make(chan string)
	for _, ci := range cs {
		go func(cv <-chan string) {
			for val := range cv {
				c <- val
			}
		}(ci)
	}
	return c
}

func countNum(str string, max int) <-chan string {
	res := make(chan string)

	go func() {
		defer close(res)

		for i := 0; i < max; i++ {
			res <- fmt.Sprintf("%s count %d", str, i)
		}
	}()

	return res
}

func main() {
	res := fanIn(countNum("John", 5), countNum("Ryan", 5), countNum("Lily", 5))

	// for i := 0; i < 15; i++ {
	// 	fmt.Println(<-res)
	// }

	timeout := time.After(time.Duration(2 * time.Second))
	for {
		select {
		case str := <-res:
			fmt.Println(str)
		case <-timeout:
			return
		}
	}
}
