package pkg

import (
	"fmt"

	"github.com/thiago-figueredo/byte-pair-encoding/go/helpers"
)

type BytePairEncodingWorker struct {
	unicodeVocabulary []int
	codePointMap      map[string]CodePointMapEntry
	maxCodePoint      *int
	codePoints        []int
	defaultMapEntry   CodePointMapEntry
}

var unicodeVocabulary = helpers.GenerateUnicodeVocabulary()

func NewBytePairEncodingWorker() *BytePairEncodingWorker {
	return &BytePairEncodingWorker{
		unicodeVocabulary: unicodeVocabulary,
		codePointMap:      make(map[string]CodePointMapEntry),
		defaultMapEntry: CodePointMapEntry{
			Count:            0,
			Indexes:          []int{},
			ReplaceCodePoint: nil,
		},
	}
}

func (w *BytePairEncodingWorker) EncodeChunk(chunk []int, config *BytePairEncodeConfig) ([]int, error) {
	w.codePoints = make([]int, len(chunk))
	copy(w.codePoints, chunk)

	for {
		w.codePointMap = make(map[string]CodePointMapEntry)

		w.codePoints = w.filterValidCodePoints(w.codePoints)

		for i := 0; i < len(w.codePoints)-1; i++ {
			bytePair := w.codePointBytePairAt(i)
			if bytePair == "" {
				continue
			}

			if config != nil && config.Debug {
				progress := float64(i) / float64(len(chunk)) * 100
				fmt.Printf("bytePair: %s (%.2f%%)\n", bytePair, progress)
			}

			entry, exists := w.codePointMap[bytePair]
			if !exists {
				entry = w.defaultMapEntry
			}

			indexSet := make(map[int]bool)
			for _, idx := range entry.Indexes {
				indexSet[idx] = true
			}
			indexSet[i] = true

			newIndexes := make([]int, 0, len(indexSet))
			for idx := range indexSet {
				newIndexes = append(newIndexes, idx)
			}

			w.codePointMap[bytePair] = CodePointMapEntry{
				Count:            entry.Count + 1,
				Indexes:          newIndexes,
				ReplaceCodePoint: entry.ReplaceCodePoint,
			}
		}

		mostRepeatedBytePair := w.getMostRepeatedBytePair()

		if mostRepeatedBytePair.Count > 1 {
			w.replaceBytePairsAt(mostRepeatedBytePair.Indexes)
		}

		hasRepeatedPairs := false
		for _, entry := range w.codePointMap {
			if entry.Count > 1 {
				hasRepeatedPairs = true
				break
			}
		}

		if !hasRepeatedPairs {
			break
		}
	}

	return w.filterValidCodePoints(w.codePoints), nil
}

func (w *BytePairEncodingWorker) filterValidCodePoints(codePoints []int) []int {
	filtered := make([]int, 0, len(codePoints))
	for _, c := range codePoints {
		if c >= 0 {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func (w *BytePairEncodingWorker) getMostRepeatedBytePair() CodePointMapEntry {
	mostRepeated := w.defaultMapEntry
	for _, current := range w.codePointMap {
		if current.Count > mostRepeated.Count {
			mostRepeated = current
		}
	}
	return mostRepeated
}

func (w *BytePairEncodingWorker) replaceBytePairsAt(indexes []int) {
	for i := 0; i < len(indexes); i++ {
		index := indexes[i]

		if i > 0 {
			previousIndex := indexes[i-1]
			if index == previousIndex+1 {
				continue
			}
		}

		bytePair := w.codePointBytePairAt(index)
		if bytePair == "" {
			continue
		}

		entry, exists := w.codePointMap[bytePair]
		if !exists {
			entry = w.defaultMapEntry
		}

		if entry.ReplaceCodePoint == nil {
			nextCodePoint, err := w.nextAvailableCodePoint(index)
			if err != nil {
				continue
			}
			entry.ReplaceCodePoint = &nextCodePoint
		}

		w.codePointMap[bytePair] = CodePointMapEntry{
			Count:            entry.Count - 1,
			Indexes:          entry.Indexes,
			ReplaceCodePoint: entry.ReplaceCodePoint,
		}

		w.codePoints[index] = *entry.ReplaceCodePoint
		if index+1 < len(w.codePoints) {
			w.codePoints[index+1] = -1
		}
	}
}

func (w *BytePairEncodingWorker) codePointBytePairAt(index int) string {
	if index < 0 || index >= len(w.codePoints) {
		return ""
	}

	firstCodePoint := w.codePoints[index]

	if index+1 >= len(w.codePoints) {
		return ""
	}

	secondCodePoint := w.codePoints[index+1]

	return fmt.Sprintf("%d%d", firstCodePoint, secondCodePoint)
}

func (w *BytePairEncodingWorker) nextAvailableCodePoint(index int) (int, error) {
	if w.maxCodePoint == nil {
		max := 0
		for _, cp := range w.codePoints {
			if cp > max {
				max = cp
			}
		}
		w.maxCodePoint = &max
	}

	maxCodePointIndex := -1
	for i, cp := range w.unicodeVocabulary {
		if cp == *w.maxCodePoint {
			maxCodePointIndex = i
			break
		}
	}

	if maxCodePointIndex == -1 {
		return 0, fmt.Errorf("could not find max code point in vocabulary")
	}

	nextCodePointIndex := (maxCodePointIndex + 1) % len(w.unicodeVocabulary)
	nextCodePoint := w.unicodeVocabulary[nextCodePointIndex]

	w.maxCodePoint = &nextCodePoint

	return nextCodePoint, nil
}
