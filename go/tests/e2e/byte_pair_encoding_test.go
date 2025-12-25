package e2e_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/thiago-figueredo/byte-pair-encoding/go/pkg"
)

func TestBytePairE2E(t *testing.T) {
	t.Run("should encode a bible txt in english", func(t *testing.T) {
		bytes, err := os.ReadFile("../../dataset/en/bible.txt")
		if err != nil {
			t.Fatalf("failed to read file: %v", err)
		}

		text := string(bytes)
		bytePair := pkg.NewBytePair()

		start := time.Now()
		config := &pkg.BytePairEncodeConfig{Debug: false}
		result, err := bytePair.Encode(text, config)
		end := time.Now()

		fmt.Printf("Time: %v\n", end.Sub(start))

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result) == 0 {
			t.Error("expected non-empty result")
		}

		if len(result) >= len(text) {
			t.Logf("warning: encoded length (%d) >= original length (%d)", len(result), len(text))
		}


		elapsed := end.Sub(start)
		maxElapsedTime := 1 * time.Second

		if elapsed > maxElapsedTime {
			t.Errorf("expected elapsed time to be less than %v, got %v", maxElapsedTime, elapsed)
		}
	})
}
