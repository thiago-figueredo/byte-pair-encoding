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
