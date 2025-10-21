// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"net"
// 	"strings"
// 	"sync"
// )
// type ChatRoom struct {
//  clients map[net.Conn]string
//  mu sync.Mutex
// }
// func NewChatRoom() *ChatRoom {
//  return &ChatRoom{
//  clients: make(map[net.Conn]string),
//  }
// }
// func (cr *ChatRoom) broadcast(message string, sender net.Conn) {
//  // TODO: Send message to all clients except sender
// }
// func (cr *ChatRoom) addClient(conn net.Conn, username string) {
//  // TODO: Add client to chat room
// }
// func (cr *ChatRoom) removeClient(conn net.Conn) {
//  // TODO: Remove client from chat room
// }
// func handleChatClient(conn net.Conn, cr *ChatRoom) {
//  // TODO: Handle individual chat client
//  // - Read username
//  // - Announce join
//  // - Read and broadcast messages
//  // - Handle disconnection

//  defer conn.Close()

//  reader := bufio.NewScanner(conn)
// 	if !reader.Scan() {
// 		return
// 	}

// 	username := strings.TrimSpace(reader.Text())
// 	if username == "" {
// 		username = "Anonymous"
// 	}
// }
// func startChatServer() {
//  // TODO: Start TCP server on port 9000
//  listener, err := net.Listen("tcp", ":9000")
//  if err != nil {
// 	 fmt.Println("Error starting chat server:", err)
// 	 return
//  }
//  defer listener.Close()

//  fmt.Println("Chat Server listening on :9000")

//  chatRoomClient := NewChatRoom()

//  for {
// 	conn, err := listener.Accept()
// 	if err != nil {
// 		fmt.Println("Error accepting connection:", err)
// 		continue
// 	}

// 	go handleChatClient(conn, chatRoomClient)
//  }
//  // TODO: Accept connections and handle in goroutines
// }
// func main() {
//  startChatServer()
// }
