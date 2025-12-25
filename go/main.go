package main

import (
	"fmt"
	"os"
	"time"

	"github.com/thiago-figueredo/byte-pair-encoding/go/pkg"
)

func main() {
	bytes, err := os.ReadFile("dataset/en/bible.txt")

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	text := string(bytes)

	bpe := pkg.NewBytePair()
	config := &pkg.BytePairEncodeConfig{Debug: false}

	start := time.Now()
	encodedText, err := bpe.Encode(text, config)
	end := time.Now()

	fmt.Printf("Time: %v\n", end.Sub(start))

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Original length: %v\n", len(text))
	fmt.Printf("Encoded length: %v\n", len(encodedText))
	fmt.Printf("Compression ratio: %v\n", float64(len(text))/float64(len(encodedText)))
}
