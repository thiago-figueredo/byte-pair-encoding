package helpers

func GenerateUnicodeVocabulary() []int {
	vocabulary := make([]int, 0, 128)

	for i := 0; i < 0x10FFFF; i++ {
		vocabulary = append(vocabulary, i)
	}

	return vocabulary
}
