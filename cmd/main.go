package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/tekeoglan/img-comp/img"
)

func main() {
	// 1. Define command-line flags
	inputFile := flag.String("input", "", "Path to the input image file (required).")
	outputFile := flag.String("output", "", "Path to save the compressed image file (required).")
	k := flag.Int("k", 50, "Number of singular values to keep (compression level).")

	// 2. Parse the flags from the command line
	flag.Parse()

	// 3. Validate user input
	if *inputFile == "" || *outputFile == "" {
		fmt.Println("Error: Both -input and -output file paths are required.")
		flag.Usage()
		os.Exit(1)
	}
	if *k <= 0 {
		fmt.Println("Error: -k must be a positive integer.")
		os.Exit(1)
	}

	fmt.Printf("Loading image from %s...\n", *inputFile)
	originalImg := img.LoadImage(*inputFile)

	fmt.Printf("Compressing the image.\n")
	compressedImg := img.Compress(originalImg, *k)

	err := img.SaveImage(*outputFile, compressedImg)
	if err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}

	fmt.Printf("Successfully saved compressed image to %s\n", *outputFile)
}
