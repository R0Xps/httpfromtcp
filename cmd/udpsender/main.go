package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	serverAddress := "localhost:42069"

	udpAddress, err := net.ResolveUDPAddr("udp", serverAddress)
	if err != nil {
		log.Fatalf("Error resolving UDP address: %s\n", err)
	}

	conn, err := net.DialUDP("udp", nil, udpAddress)
	if err != nil {
		log.Fatalf("Error dialing UDP: %s\n", err)
	}
	defer conn.Close()

	fmt.Printf("Connected to server %s. Type your message and press enter to send. Press Ctrl+C to exit.\n", serverAddress)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("Error reading input: %s\n", err)
		}
		_, err = conn.Write([]byte(message))
		if err != nil {
			log.Fatalf("Error sending message: %s\n", err)
		}
	}
}
