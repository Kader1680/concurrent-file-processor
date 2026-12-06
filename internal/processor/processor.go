package processor

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

func ProcessorFile(files []string) (string, error, int, string){
	for _, file := range(files) {
		fileName := filepath.Base(file)
		data, err := os.ReadFile(file)
		hash := sha256.Sum256(data)

		if err != nil {
			return "", fmt.Errorf("failed to read file: %w", err), 0, ""
		}
		
	
		return hex.EncodeToString(hash[:]), nil, len(data), fileName
	}


	
}