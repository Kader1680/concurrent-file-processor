package processor

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kader1680/concurrent-file-processor/internal/models"
)

func ProcessorFile(file string) (models.Result, error){
	data, err := os.ReadFile(file)
	hash := sha256.Sum256(data)
	

	if err != nil {
		return models.Result{}, fmt.Errorf("failed to read file: %w", err)
	}

	results :=  models.Result{
		Name : filepath.Base(file),
		Size: len(data),
		SHA256: hex.EncodeToString(hash[:]),
		Status: "done",
	}

	var files []models.Result
	files = append(files, results)
	return results, nil

}