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