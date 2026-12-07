package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Kader1680/concurrent-file-processor/internal/processor/directory"
)

func main() {

	// create both channel for the jobs send by the main and sen back by worker to the main 

	jobs := make(chan string, 10)
	result := make(chan string, 10)

	var wg sync.WaitGroup
	
    start := time.Now()

    results, err := directory.ProcessDirectory("uploads")
    if err != nil {
        log.Fatal(err)
    }

    elapsed := time.Since(start)

    for _, result := range results {
        fmt.Printf(
            "%s | %d bytes | %s\n",
            result.Name,
            result.Size,
            result.SHA256,
        )
    }

    fmt.Println("--------------------")
    fmt.Printf("Processed: %d files\n", len(results))
    fmt.Printf("Duration: %s\n", elapsed)
}