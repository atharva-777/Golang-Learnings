package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	var a int = 5
	b := a + 4 // short hand declaration no var required
	// a = b

	fmt.Println("Values ", a, b)

	name := flag.String("name", "World", "name to greet")
	flag.Parse()
	fmt.Printf("Hello, %s!\n", *name)

	// simple goroutine demo
	done := make(chan struct{})
	go func() {
		fmt.Println("Working in a goroutine...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("Goroutine done")
		close(done)
	}()
	<-done
	fmt.Println("Program finished")
}
