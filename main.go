package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(5)

	counter := 0

	for i := 0; i < 5; i++ {
		go func() {
			mu.Lock()
			counter++
			mu.Unlock()

			wg.Done()
		}()
	}

	wg.Wait()
	fmt.Println(counter)
}

func MaxInt(a, b int) int {
	if a >= b {
		return a
	}

	return b
}
