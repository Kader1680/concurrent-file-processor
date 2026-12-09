package processor

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "io"
    "os"
    "path/filepath"

    "github.com/Kader1680/concurrent-file-processor/internal/models"
)

func ProcessFile(path string) (models.Result, error) {
    file, err := os.Open(path)
    if err != nil {
        return models.Result{}, fmt.Errorf("failed to open file %s: %w", path, err)
    }
    defer file.Close()

    hash := sha256.New()

    size, err := io.Copy(hash, file)
    if err != nil {
        return models.Result{}, fmt.Errorf("failed to read file %s: %w", path, err)
    }

    result := models.Result{
        Name:   filepath.Base(path),
        Size:   size,
        SHA256: hex.EncodeToString(hash.Sum(nil)),
        Status: "success",
    }

    return result, nil
}