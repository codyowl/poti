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
	// Reading file as bytes
	data, err := readFile(inputFile)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	
	// step 2 counting the frequencies 
	freq := countFrequencies(data)

	// temporarily using it so that it wont show us an error 
	_ = freq
	fmt.Println("\n✓ Frequency counting complete!")

	if len(data) == 0 {
		fmt.Println("Error: File is empty")
		os.Exit(1)
	}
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


// Read file and return bytes
func readFile(filename string) ([]byte, error) {
	fmt.Println("=== STEP 1: READING FILE ===")
	fmt.Printf("Reading: %s\n", filename)
	
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}
	
	fmt.Printf("✓ File read successfully\n")
	fmt.Printf("  Size: %d bytes\n", len(data))
	fmt.Printf("  Preview: %s\n", string(data[:min(50, len(data))]))
	
	return data, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Couting the number of occurences 
// STEP 2: Count how many times each byte appears
func countFrequencies(data []byte) map[byte]int {
	fmt.Println("\n=== STEP 2: COUNTING FREQUENCIES ===")
	
	// Create empty map
	freq := make(map[byte]int)
	
	// Count each byte
	for _, b := range data {
		freq[b]++
	}
	
	// Display results
	fmt.Printf("Total bytes: %d\n", len(data))
	fmt.Printf("Unique bytes: %d\n\n", len(freq))
	
	// Show top 10 most frequent bytes
	fmt.Println("Top 10 most frequent bytes:")
	
	// Convert map to slice for easier sorting/limiting
	type byteCount struct {
		byteVal byte
		count   int
	}
	var counts []byteCount
	for b, c := range freq {
		counts = append(counts, byteCount{b, c})
	}
	
	// Simple bubble sort to get top frequencies (good enough for small data)
	for i := 0; i < len(counts)-1; i++ {
		for j := 0; j < len(counts)-i-1; j++ {
			if counts[j].count < counts[j+1].count {
				counts[j], counts[j+1] = counts[j+1], counts[j]
			}
		}
	}
	
	// Display top 10
	displayCount := 10
	if len(counts) < 10 {
		displayCount = len(counts)
	}
	
	for i := 0; i < displayCount; i++ {
		b := counts[i].byteVal
		c := counts[i].count
		
		if b >= 32 && b <= 126 {
			// Printable character
			fmt.Printf("  '%c' (byte %3d): %d times\n", b, b, c)
		} else {
			// Non-printable (like newline, tab, etc.)
			fmt.Printf("  byte %3d: %d times\n", b, c)
		}
	}
	
	return freq
}
