package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Define command-line flags
	var compressFile string
	var decompressFile string

	flag.StringVar(&compressFile, "compress", "", "File to compress")
	flag.StringVar(&decompressFile, "decompress", "", "File to decompress")

	// Custom usage message
	flag.Usage = func() {
		fmt.Println("Huffman File Compressor")
		fmt.Println("\nUsage:")
		fmt.Println("  Compress:   go run huffman.go --compress <filename>")
		fmt.Println("  Decompress: go run huffman.go --decompress <filename>")
		fmt.Println("\nExamples:")
		fmt.Println("  go run huffman.go --compress test.txt")
		fmt.Println("  go run huffman.go --decompress test.txt.pot")
		fmt.Println("\nOutput:")
		fmt.Println("  Compression creates:   <filename>.pot")
		fmt.Println("  Decompression creates: <filename>.txt")
	}

	// Parse flags
	flag.Parse()

	// Handle modes
	if compressFile != "" {
		handleCompress(compressFile)
	} else if decompressFile != "" {
		handleDecompress(decompressFile)
	} else {
		fmt.Println("Error: Please specify --compress or --decompress")
		flag.Usage()
		os.Exit(1)
	}
}

func handleCompress(inputFile string) {
	outputFile := generateOutputFilename(inputFile, ".pot")

	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║     COMPRESSION                        ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("\nInput file:  %s\n", inputFile)
	fmt.Printf("Output file: %s\n\n", outputFile)

	// TODO: Add your compression steps here
	// 1. Read file as bytes
	// 2. Count frequencies
	// 3. Build Huffman tree
	// 4. Generate codes
	// 5. Encode data
	// 6. Pack bits
	// 7. Save to .pot file

	fmt.Println("TODO: Implement compression")
}

func handleDecompress(inputFile string) {
	outputFile := generateOutputFilename(inputFile, ".txt")

	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║     DECOMPRESSION                      ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("\nInput file:  %s\n", inputFile)
	fmt.Printf("Output file: %s\n\n", outputFile)

	// TODO: Add your decompression steps here
	// 1. Read .pot file
	// 2. Extract metadata and compressed data
	// 3. Rebuild tree
	// 4. Unpack bits
	// 5. Decode data
	// 6. Save to .txt file

	fmt.Println("TODO: Implement decompression")
}

func generateOutputFilename(inputFile string, newExtension string) string {
	if newExtension == ".pot" {
		// Compression: add .pot extension
		return inputFile + ".pot"
	} else {
		// Decompression: remove .pot and add new extension
		basename := strings.TrimSuffix(inputFile, ".pot")
		return basename + newExtension
	}
}