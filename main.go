package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("Unable to open file.", err)
	}

	bytes := make([]byte, 8)

	for {
		n, err := file.Read(bytes)
		if errors.Is(err, io.EOF) {
			break
		}
		fmt.Println("read:", string(bytes[:n]))
	}
}
