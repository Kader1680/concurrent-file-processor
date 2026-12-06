package main

import (
	"fmt"
	"log"
	"github.com/Kader1680/concurrent-file-processor/internal/processor"
)

func main() {
	for _, file := range "/uploads" {
		
		content, err, size, filename :=  processor.ProcessorFile(file)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("SHA 256:", content, "| size: ", size, "| file name: ", filename)
	} 
	
}