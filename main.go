package main

import (
    "fmt"
    "sync"
)

func main() {
    var wg sync.WaitGroup
    wg.Add(5)

    counter := 0

    for i := 0; i < 5; i++ {
        go func() {
            counter++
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