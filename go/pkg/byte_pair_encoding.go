package pkg

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/thiago-figueredo/byte-pair-encoding/go/helpers"
)

type BytePair struct {
	startTime                 *time.Time
	endTime                   *time.Time
	maxSingleThreadTextLength int
}

func NewBytePair() *BytePair {
	return &BytePair{
		maxSingleThreadTextLength: 100000,
	}
}

func (b *BytePair) Encode(text string, config *BytePairEncodeConfig) ([]int, error) {
	numberOfCoroutines := 1_000_000

	if config != nil && config.Debug {
		now := time.Now()
		b.startTime = &now
		fmt.Printf("Encoding text with %d coroutines\n", numberOfCoroutines)
	}

	text = b.removeExcludedChars(text)

	codePoints := b.getCodePoints(text)

	if len(codePoints) <= b.maxSingleThreadTextLength {
		return b.EncodeChunkWithWorker(codePoints, config)
	}

	chunkSize := len(codePoints) / numberOfCoroutines

	if chunkSize == 0 {
		chunkSize = 1
	}

	chunks := helpers.ChunkArray(codePoints, chunkSize)

	resultChan := make(chan BytePairWorkerEncodeResult, len(chunks))

	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			worker := NewBytePairEncodingWorker()
			encoded, err := worker.EncodeChunk(chunk, config)
			resultChan <- BytePairWorkerEncodeResult{data: encoded, err: err}
		}(chunk)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	encodedCodePoints, err := b.buildEncodedCodePoints(resultChan)

	if err != nil {
		return nil, err
	}

	b.logElapsedTimeIfEnabled(config)

	return b.filterValidCodePoints(encodedCodePoints), nil
}

func (b *BytePair) filterValidCodePoints(codePoints []int) []int {
	filtered := make([]int, 0, len(codePoints))
	for _, c := range codePoints {
		if c >= 0 {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func (b *BytePair) getCodePoints(text string) []int {
	codePoints := make([]int, 0, len(text))

	for _, c := range text {
		codePoints = append(codePoints, b.getCodePoint(c))
	}

	return codePoints
}

func (b *BytePair) EncodeChunkWithWorker(codePoints []int, config *BytePairEncodeConfig) ([]int, error) {
	worker := NewBytePairEncodingWorker()
	result, err := worker.EncodeChunk(codePoints, config)

	if err != nil {
		return nil, err
	}
	b.logElapsedTimeIfEnabled(config)
	return result, nil
}

func (b *BytePair) getCodePoint(c rune) int {
	return int(c)
}

func (b *BytePair) logElapsedTimeIfEnabled(config *BytePairEncodeConfig) {
	if config != nil && config.Debug && b.startTime != nil {
		b.endTime = new(time.Time)
		*b.endTime = time.Now()
		elapsed := b.endTime.Sub(*b.startTime)
		fmt.Printf("Encoding completed in %v\n", elapsed)
	}
}

func (b *BytePair) removeExcludedChars(text string) string {
	excludedChars := []string{"\r", "\n", "  "}

	for _, char := range excludedChars {
		text = strings.ReplaceAll(text, char, "")
	}

	return text
}

func (b *BytePair) buildEncodedCodePoints(resultChan chan BytePairWorkerEncodeResult) ([]int, error) {
	encodedCodePoints := make([]int, 0)

	for res := range resultChan {
		if res.err != nil {
			return nil, res.err
		}

		encodedCodePoints = append(encodedCodePoints, res.data...)
	}

	return encodedCodePoints, nil
}
