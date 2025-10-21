package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

// ChatRoom struct: holds all connected clients safely
type ChatRoom struct {
	mu      sync.Mutex
	clients map[net.Conn]string // each connection maps to a username
}

// Creates a new ChatRoom instance
func NewChatRoom() *ChatRoom {
	return &ChatRoom{clients: make(map[net.Conn]string)}
}

// Adds a client connection to the chat room
func (cr *ChatRoom) addClient(c net.Conn, name string) {
	cr.mu.Lock()              // lock while modifying shared data
	cr.clients[c] = name      // store connection and username
	cr.mu.Unlock()            // unlock after done
}

// Removes a client and returns their username
func (cr *ChatRoom) removeClient(c net.Conn) (name string) {
	cr.mu.Lock()
	name = cr.clients[c]
	delete(cr.clients, c)
	cr.mu.Unlock()
	return
}

// Sends a message to all clients except the sender
func (cr *ChatRoom) broadcast(line string, skip net.Conn) {
	cr.mu.Lock()
	// snapshot connections so writing doesn’t block the lock
	conns := make([]net.Conn, 0, len(cr.clients))
	for c := range cr.clients {
		if skip != nil && c == skip {
			continue // skip sender
		}
		conns = append(conns, c)
	}
	cr.mu.Unlock()

	// now send message to each connection
	for _, c := range conns {
		fmt.Fprintln(c, line)
	}
}

// Handles communication for one connected client
func handleChatClient(conn net.Conn, cr *ChatRoom) {
	defer conn.Close() // ensure connection closes when function ends

	reader := bufio.NewScanner(conn)

	// --- Step 1: Read username from client ---
	if !reader.Scan() { // no username sent (client disconnected early)
		return
	}
	username := strings.TrimSpace(reader.Text())
	if username == "" {
		username = "Anonymous"
	}

	// --- Step 2: Add client and announce join ---
	cr.addClient(conn, username)
	cr.broadcast("*** "+username+" joined the chat ***", nil)

	// --- Step 3: Read messages from this client ---
	for reader.Scan() {
		text := reader.Text()

		// If the user types "exit", break the loop and disconnect
		if strings.EqualFold(text, "exit") {
			break
		}

		// Format message as [Username]: Message
		cr.broadcast("["+username+"]: "+text, conn)
	}

	// --- Step 4: Remove client and announce leave ---
	cr.broadcast("*** "+cr.removeClient(conn)+" left the chat ***", nil)
}

// Starts the TCP server and listens for clients
func startChatServer() {
	ln, err := net.Listen("tcp", ":9000") // listen on port 9000
	if err != nil {
		fmt.Println("listen error:", err)
		return
	}
	defer ln.Close()
	fmt.Println("Server listening on :9000")

	cr := NewChatRoom() // create one shared chat room

	// accept clients continuously
	for {
		conn, err := ln.Accept() // wait for a new connection
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}
		// handle each client in its own goroutine (concurrently)
		go handleChatClient(conn, cr)
	}
}

func main() {
	startChatServer()
}
