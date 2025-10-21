package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	// Optional: pass an ID to identify this server (e.g., "S1", "HCM", etc.)
	id := "S1"
	if len(os.Args) > 1 {
		id = os.Args[1]
	}

	// 1) Open a UDP socket on port 9001 for all interfaces
	conn, err := net.ListenPacket("udp", ":9001")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	fmt.Println("UDP Pong server listening on :9001 with id:", id)

	for {
		// 2) Read an incoming UDP packet (blocks until something arrives)
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}

		// 3) (Optional) Examine the request data (not strictly needed)
		_ = string(buf[:n]) // e.g., "PING <n>" — ignored here

		// 4) Write the response back to the same address
		//    RTT = time from client Send -> client Receive
		resp := []byte("PONG " + id)
		if _, err := conn.WriteTo(resp, addr); err != nil {
			fmt.Println("write error:", err)
			continue
		}
	}
}
