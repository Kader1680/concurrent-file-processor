package main

import (
    "fmt"
    "log"
    "time"

    "github.com/Kader1680/concurrent-file-processor/internal/processor/directory"
)

func main() {
    start := time.Now()

    results, err := directory.ProcessDirectory("uploads")
    if err != nil {
        log.Fatal(err)
    }

    elapsed := time.Since(start)

    fmt.Println("\nProcessed files:")
    fmt.Println("--------------------")

    for _, result := range results {
        fmt.Printf(
            "%s | %d bytes | %s | %s\n",
            result.Name,
            result.Size,
            result.SHA256,
            result.Status,
        )
    }

    fmt.Println("--------------------")
    fmt.Printf("Processed: %d files\n", len(results))
    fmt.Printf("Duration: %s\n", elapsed)
}