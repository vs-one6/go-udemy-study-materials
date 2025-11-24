package main
// concurrency
// running multiple tasks simultaneously
//using go routines`
// idea of go routines is to run multiple functions concurrently
// go routines are lightweight threads managed by go runtime
// we can create go routine by using go keyword before function call
// when we prefix a function call with go keyword it runs in separate go routine
// main function runs in main go routine
// when main function exits all other go routines are terminated
// so we need to make sure main function waits for other go routines to complete before exiting
// we can use sync.WaitGroup to wait for multiple go routines to complete
// WaitGroup provides a way to wait for a collection of go routines to finish
// we can add number of go routines to wait group using Add method
// and call Done method when go routine completes
// main function can call Wait method to block until all go routines have completed
//channels
// channels are used to communicate between go routines
// channels provide a way for one go routine to send data to another go routine
// we can create channel using make function
// we can send data to channel using <- operator
// and receive data from channel using <- operator
// channels are typed so we need to specify type of data that will be sent through channel
// we can use buffered channels to allow multiple values to be sent without blocking
// unbuffered channels block the sender until receiver is ready to receive the value
// select statement
// select statement is used to wait on multiple channel operations
// it blocks until one of the channel operations is ready
// we can use select statement to implement timeouts and non-blocking operations
// we can also use default case in select statement to perform non-blocking operations
// example of using go routines channels and wait groups together
import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup, ch chan<- string) {
	defer wg.Done()
	time.Sleep(time.Second) // simulate work
	result := fmt.Sprintf("worker %d done", id)
	ch <- result
}

func main() {
	var wg sync.WaitGroup
	ch := make(chan string, 5) // buffered channel

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg, ch)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for msg := range ch {
		fmt.Println(msg)
	}
}		 
