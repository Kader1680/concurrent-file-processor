package worker

import (
    "log"
    "sync"

    "github.com/Kader1680/concurrent-file-processor/internal/models"
    "github.com/Kader1680/concurrent-file-processor/internal/processor"
)

func Worker(
    id int,
    jobs <-chan string,
    results chan<- models.Result,
    wg *sync.WaitGroup,
) {
    defer wg.Done()

    for job := range jobs {
        log.Printf("Worker %d processing: %s", id, job)

        result, err := processor.ProcessFile(job)
        if err != nil {
            log.Printf("Worker %d failed: %v", id, err)
            continue
        }

        results <- result
    }
}