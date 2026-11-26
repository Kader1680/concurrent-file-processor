package processor

import (
    "os"
    "path/filepath"
    "testing"
)

func TestProcessFile(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "test.txt")

    err := os.WriteFile(path, []byte("hello golang"), 0644)
    if err != nil {
        t.Fatal(err)
    }

    result := ProcessFile(Job{
        ID:       "job-1",
        FilePath: path,
    })

    if result.Error != "" {
        t.Fatalf("processing failed: %s", result.Error)
    }

    if result.Size != 12 {
        t.Errorf("expected size 12, got %d", result.Size)
    }

    if result.SHA256 == "" {
        t.Error("expected SHA256 hash")
    }
}