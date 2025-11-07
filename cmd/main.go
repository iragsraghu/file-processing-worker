package main

import (
	"fmt"
	"log"

	processor "github.com/iragsraghu/file-processing-worker/internal"
)

func main() {
	input, maxConcurrency := "./input", 3

	count, err := processor.ProcessInputDir(input, maxConcurrency)
	if err != nil {
		log.Fatalf("Failed to find ./input directories")
	}
	if count == 0 {
		fmt.Println("No pending folders found to process.")
	} else {
		fmt.Println("Process is completed!!!")
	}
}
