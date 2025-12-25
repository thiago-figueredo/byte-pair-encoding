package pkg

type CodePointMapEntry struct {
	Count            int
	Indexes          []int
	ReplaceCodePoint *int
}

type BytePairEncodeConfig struct {
	Debug bool
}

type BytePairWorkerEncodeResult struct {
	data []int
	err  error
}
