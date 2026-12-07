package directory

import (
    "fmt"
    "log"
    "os"
    "path/filepath"

    "github.com/Kader1680/concurrent-file-processor/internal/models"
    "github.com/Kader1680/concurrent-file-processor/internal/processor"
)

func ProcessDirectory(dir string) ([]models.Result, error) {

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

        result, err := processor.ProcessorFile(path)
        if err != nil {
            log.Printf("Failed to process %s: %v", path, err)
            continue
        }

        results = append(results, result)
    }

    return results, nil
}