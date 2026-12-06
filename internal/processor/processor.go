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

func ProcessorFile(file string) (models.Result, error){

	f, err  := os.Open(file)
	if err != nil {
		return models.Result{}, fmt.Errorf("can't open file: %w", err)
	}
	defer f.Close()

	if err != nil {
		return models.Result{}, fmt.Errorf("failed to read file: %w", err)
	}

	hash := sha256.New()
	size, err := io.Copy(hash, f)

 	if err != nil {
        return models.Result{}, fmt.Errorf("failed to process file: %w", err)
    }
	results :=  models.Result{
		Name : filepath.Base(file),
		Size: size,
		SHA256: hex.EncodeToString(hash.Sum(nil)),
		Status: "success",
	}

	return results, nil

}