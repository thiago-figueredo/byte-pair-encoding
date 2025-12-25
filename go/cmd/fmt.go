package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func formatGoFile(path string, file os.DirEntry) {
	if file.IsDir() || !strings.HasSuffix(file.Name(), ".go") {
		return
	}

	if !strings.HasSuffix(file.Name(), ".go") {
		return
	}

	fullPath := filepath.Join(path, file.Name())

	fmt.Println("formatting", fullPath)

	goimportsPath := os.ExpandEnv("$HOME/go/bin/goimports")

	cmd := exec.Command(goimportsPath, "-w", fullPath)

	err := cmd.Run()

	if err != nil {
		fmt.Printf("Error running goimports: %v", err)
	}
}

func formatGoFiles(path string) error {
	files, err := os.ReadDir(path)

	if err != nil {
		fmt.Println(err)
		return err
	}

	for _, file := range files {
		if !file.IsDir() {
			formatGoFile(path, file)
			continue
		}

		err := formatGoFiles(path + "/" + file.Name())

		if err != nil {
			fmt.Println(err)
			return err
		}
	}

	return nil
}

func main() {
	err := formatGoFiles(".")

	if err != nil {
		fmt.Printf("Error formatting Go files: %v", err)
	}
}
