package directory

import (
    "fmt"
    "os"
    "path/filepath"
    "sync"

    "github.com/Kader1680/concurrent-file-processor/internal/models"
    "github.com/Kader1680/concurrent-file-processor/internal/worker"
)

func ProcessDirectory(dir string) ([]models.Result, error) {
    entries, err := os.ReadDir(dir)
    if err != nil {
        return nil, fmt.Errorf("failed to read directory: %w", err)
    }

    const workerCount = 3

    jobs := make(chan string, 20)
    results := make(chan models.Result, 20)

    var wg sync.WaitGroup

    for i := 1; i <= workerCount; i++ {
        wg.Add(1)
        go worker.Worker(i, jobs, results, &wg)
    }

    go func() {
        defer close(jobs)

        for _, entry := range entries {
            if entry.IsDir() {
                continue
            }

            path := filepath.Join(dir, entry.Name())
            jobs <- path
        }
    }()

    go func() {
        wg.Wait()
        close(results)
    }()

    var processedResults []models.Result

    for result := range results {
        processedResults = append(processedResults, result)
    }

    return processedResults, nil
}