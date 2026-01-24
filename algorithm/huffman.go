package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"sort"
)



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

	// step 3 using the freq to create the huffman tree structure
	root := buildHuffmanTree(freq)

	// Temporary: Use root so Go doesn't complain
	_ = root
	
	// TODO: Next steps
	fmt.Println("\n✓ Tree building complete!")
	fmt.Println("\nTODO: Next - generate codes from tree")

	// step 4 generating codes for the huffman tree structure adhering to the left ->0. right -> 1 norm
	fmt.Println("\n=== STEP 4: GENERATING CODES BASED ON HUFFMAN TREE ===")
	codes := generateCodes(root)
	fmt.Println("\nGenerated Codes:")
	for b, code := range codes {
    	fmt.Printf("Byte %d ('%c'): %s\n", b, b, code)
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

// huffman tree helper functions
// Node represents a node in the Huffman tree
type Node struct {
	Char  byte  // The byte value (only used in leaf nodes)
	Freq  int   // Frequency/count
	Left  *Node // Left child (0)
	Right *Node // Right child (1)
}

// helper function to use sort as per go's chema to sort our node list
type NodeList []*Node

// Implement sort.Interface so we can sort nodes by frequency
func (n NodeList) Len() int {
	return len(n)
}

func (n NodeList) Less(i, j int) bool {
	return n[i].Freq < n[j].Freq // Sort by frequency (smallest first)
}

func (n NodeList) Swap(i, j int) {
	n[i], n[j] = n[j], n[i]
}


// STEP 3: Build Huffman tree from frequency map
func buildHuffmanTree(freq map[byte]int) *Node {
	fmt.Println("\n=== STEP 3: BUILDING HUFFMAN TREE ===")
	
	// Create a leaf node for each byte
	var nodes NodeList
	for byteVal, count := range freq {
		node := &Node{
			Char: byteVal,
			Freq: count,
		}
		nodes = append(nodes, node)
	}
	
	fmt.Printf("Created %d leaf nodes\n", len(nodes))
	
	// Edge case: only one unique byte
	if len(nodes) == 1 {
		fmt.Println("Only one unique byte - creating simple tree")
		return &Node{
			Freq:  nodes[0].Freq,
			Left:  nodes[0],
			Right: nil,
		}
	}
	
	// Build tree by repeatedly combining two smallest nodes
	round := 1
	for len(nodes) > 1 {
		// Sort to get smallest two
		sort.Sort(nodes)
		
		// Take two smallest
		left := nodes[0]
		right := nodes[1]
		
		// Create parent node
		parent := &Node{
			Freq:  left.Freq + right.Freq,
			Left:  left,
			Right: right,
		}
		
		// Show progress of tree structure
		fmt.Printf("Round %d: Combine (%d) + (%d) = (%d)\n", 
				round, left.Freq, right.Freq, parent.Freq)
		 
		
		// Remove the two smallest, add parent
		nodes = append([]*Node{parent}, nodes[2:]...)
		
		round++
	}
	
	fmt.Printf("✓ Tree built in %d rounds\n", round-1)
	
	// Return the root (last remaining node)
	return nodes[0]
}


// generateCodes traverses the Huffman tree and generates binary codes for each byte
func generateCodes(root *Node) map[byte]string {
    codes := make(map[byte]string)
    
    // Handle edge case: if there's only one unique byte in the file
    if root.Left == nil && root.Right == nil {
        // Single byte gets code "0"
        codes[root.Char] = "0"
        return codes
    }
    
    // Start recursive traversal from root with empty code
    traverseAndGenerateCodes(root, "", codes)
    return codes
}


// helper function to build the codes for the huffman tree
/*
The idea is need to traverse all the nodes, if the node does have a left child add 0 else if its 
a right child add 1
*/
func traverseAndGenerateCodes(node *Node, currentCode string, codes map[byte]string) {
    
    if node.Left == nil && node.Right == nil {
        codes[node.Char] = currentCode
        return
    }
    
    // Recursive case: traverse left and right subtrees
    if node.Left != nil {
        traverseAndGenerateCodes(node.Left, currentCode+"0", codes)
    }
    if node.Right != nil {
        traverseAndGenerateCodes(node.Right, currentCode+"1", codes)
    }
}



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