# Byte Pair Encoding - Go Implementation

Go implementation of the Byte Pair Encoding (BPE) algorithm with concurrent processing using goroutines.

## Prerequisites

- Go 1.21 or higher

## Installation

```bash
go mod tidy
```

## Running

```bash
go run main.go
```

## Testing

### Run all tests
```bash
go test ./tests/...
```

### Run unit tests only
```bash
go test ./tests/unit/
```

### Run e2e tests only
```bash
go test ./tests/e2e/
```

### Run tests with verbose output
```bash
go test -v ./tests/...
```

### Run tests with coverage
```bash
go test -cover ./tests/...
```

## Project Structure

```
.
├── go.mod                          # Go module definition
├── main.go                         # Example usage
├── src/
│   ├── byte_pair_encoding.go       # Main BPE implementation with goroutines
│   ├── byte_pair_encoding_worker.go # Worker logic for encoding chunks
│   ├── types.go                    # Type definitions
│   └── helpers/
│       ├── array.go                # Array utility functions
│       └── unicode.go              # Unicode vocabulary generation
└── tests/
    ├── unit/
    │   └── byte_pair_encoding_test.go  # Unit tests
    └── e2e/
        └── byte_pair_encoding_test.go  # End-to-end tests
```

## Features

- **Concurrent Processing**: Uses Go goroutines for parallel chunk processing
- **Efficient Memory Usage**: Leverages Go's native data structures
- **Unicode Support**: Proper handling of Unicode code points using rune type
- **Debug Mode**: Optional debug output with timing information

## Algorithm

The BPE algorithm:
1. Converts text to code points
2. Finds the most repeated byte pair
3. Replaces all occurrences with a new code point
4. Repeats until no more repeated pairs exist

## Configuration

```go
config := &src.BytePairEncodeConfig{
    Debug: true,  // Enable debug output
}
```


