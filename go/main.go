package main

import (
	"fmt"
	"os"
	"runtime/trace"
	"time"

	"github.com/thiago-figueredo/byte-pair-encoding/go/pkg"
)

func printStats(encodedText []int, text string, elapsed time.Duration) {
	fmt.Printf("Time: %v\n", elapsed)
	fmt.Printf("Original length: %v\n", len(text))
	fmt.Printf("Encoded length: %v\n", len(encodedText))
	fmt.Printf("Compression ratio: %v\n", float64(len(text))/float64(len(encodedText)))
}

func createTraceFile(fileName string) ( *os.File, error) {
	traceFile, err := os.Create(fileName)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return nil, err
	}

	return traceFile, nil
}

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

	traceFile, err := createTraceFile("trace.out")

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	defer traceFile.Close()

	if err := trace.Start(traceFile); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	encodedText, err := bpe.Encode(text, config)
	end := time.Now()

	defer trace.Stop()

	printStats(encodedText, text, end.Sub(start))

}
