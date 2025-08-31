package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {

	filePath := "messages.txt"

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("Unable to open file %s. %s", filePath, err)
	}

	lines := getLinesChannel(file)

	for line := range lines {
		fmt.Println("read:", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)
	go func() {
		defer f.Close()
		defer close(lines)
		bytes := make([]byte, 8)
		currentLine := ""

		for {
			n, err := f.Read(bytes)
			if err != nil {
				lines <- currentLine

				if !errors.Is(err, io.EOF) {
					fmt.Printf("error: %s\n", err)
				}
				return
			}

			parts := strings.Split(string(bytes[:n]), "\n")
			currentLine += parts[0]

			for i := 1; i < len(parts); i++ {
				lines <- currentLine
				currentLine = parts[i]
			}

			if bytes[n-1] == '\n' {
				lines <- currentLine
				currentLine = ""
			}
		}
	}()
	return lines
}
