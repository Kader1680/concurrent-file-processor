package directory

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/Kader1680/concurrent-file-processor/internal/models"
	"github.com/Kader1680/concurrent-file-processor/internal/processor"
	"github.com/Kader1680/concurrent-file-processor/internal/worker"
)

func ProcessDirectory(dir string) ([]models.Result, error) {


	jobs := make(chan string, 20)
	var wg sync.WaitGroup


	for i := 1; i <= 3; i++ {
    wg.Add(1)
    go worker.Worker(i, jobs, &wg)
	}

	
    entries, err := os.ReadDir(dir)
    if err != nil {
        return nil, fmt.Errorf("failed to read directory: %w", err)
    }

    var results []models.Result

    for _, entry := range entries {

        if entry.IsDir() {
            continue
        }

        path := filepath.Join(dir, entry.Name())

        result, err :=  processor.ProcessorFile(path)
        if err != nil {
            log.Printf("Failed to process %s: %v", path, err)
            continue
        }

        results = append(results, result)
    }

    close(jobs)
    wg.Wait()

    return results, nil
}