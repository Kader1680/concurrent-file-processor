package main

import (
	"fmt"
	"log"
	"github.com/Kader1680/concurrent-file-processor/internal/processor"
)

func main() {
	content, err, size :=  processor.ProcessorFile("uploads/hello.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("SHA 256:", content, "| size: ", size)
}