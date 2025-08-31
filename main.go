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
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("Unable to open file.", err)
	}

	bytes := make([]byte, 8)
	currentLine := ""

	for {
		n, err := file.Read(bytes)
		if errors.Is(err, io.EOF) {
			fmt.Println("read:", currentLine)
			break
		}

		parts := strings.Split(string(bytes[:n]), "\n")
		currentLine += parts[0]

		for i := 1; i < len(parts); i++ {
			fmt.Println("read:", currentLine)
			currentLine = parts[i]
		}

		if bytes[n-1] == '\n' {
			fmt.Println("read:", currentLine)
			currentLine = ""
		}
	}
}
