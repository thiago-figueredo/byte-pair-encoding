package helpers

func ChunkArray[T any](array []T, size int) [][]T {
	chunks := make([][]T, 0, len(array)/size)

	for i := 0; i < len(array); i += size {
		end := i + size
		if end > len(array) {
			end = len(array)
		}
		chunks = append(chunks, array[i:end])
	}

	return chunks

}
