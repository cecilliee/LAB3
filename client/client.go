package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// Function that runs the chat client logic
func chatRoomClient(username string) error {
	// Connect to the chat server at localhost:9000
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		return err
	}
	defer conn.Close()

	// --- Step 1: Send username to the server ---
	fmt.Fprintln(conn, username)

	// --- Step 2: Goroutine to continuously read messages from server ---
	go func() {
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			fmt.Println(sc.Text()) // print any message from server
		}
		// If server closes, exit client
		os.Exit(0)
	}()

	// --- Step 3: Read user input and send to server ---
	in := bufio.NewScanner(os.Stdin)
	for {
		if !in.Scan() {
			break
		}
		line := in.Text()

		// Send what user typed to server
		fmt.Fprintln(conn, line)

		// If user types "exit", leave chat
		if strings.EqualFold(strings.TrimSpace(line), "exit") {
			break
		}
	}

	return nil
}

// Main function: run client with provided username
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run client.go <username>")
		return
	}

	username := os.Args[1]
	if err := chatRoomClient(username); err != nil {
		fmt.Println("client error:", err)
	}
}
