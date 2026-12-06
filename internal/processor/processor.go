package processor

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func ProcessorFile(filepath string) (string, error, int){
	data, err := os.ReadFile(filepath)
	hash := sha256.Sum256(data)
	

	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err), 0
	}
	

	return hex.EncodeToString(hash[:]), nil, len(data)
}