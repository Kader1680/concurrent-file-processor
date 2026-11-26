package processor

import (
    "crypto/sha256"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"
)

func ProcessFile(job Job) Result {
    result := Result{
        JobID:       job.ID,
        FileName:    filepath.Base(job.FilePath),
        ProcessedAt: time.Now(),
    }

    file, err := os.Open(job.FilePath)
    if err != nil {
        result.Error = err.Error()
        return result
    }
    defer file.Close()

    info, err := file.Stat()
    if err != nil {
        result.Error = err.Error()
        return result
    }

    hash := sha256.New()

    if _, err := io.Copy(hash, file); err != nil {
        result.Error = err.Error()
        return result
    }

    result.Size = info.Size()
    result.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))

    return result
}