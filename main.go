package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		listenerConn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("New connection from", listenerConn.RemoteAddr())

		lines := getLinesChannel(listenerConn)
		for line := range lines {
			fmt.Println(line)
		}
		fmt.Println("Closing connection from", listenerConn.RemoteAddr())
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
