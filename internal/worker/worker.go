package worker

import (
	"fmt"
	"sync"
)

// id for indentify the worker
// to recevier the file path
//
func Worker(id int, jobs <-chan string, wg *sync.WaitGroup){

	defer wg.Done()
	for job := range jobs {
		
        fmt.Printf("Worker %d processing %s\n", id, job)

    }
}