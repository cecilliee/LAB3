package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

// Config: tweak these for your lab runs
const (
	pingsPerServer = 5                     // how many pings to send to each server
	timeout        = 800 * time.Millisecond // per-ping wait before marking timeout
	interval       = 200 * time.Millisecond // delay between pings to the same server
)

type stats struct {
	sent     int
	received int
	sumRTT   time.Duration
}

func pingOnce(server string) (time.Duration, error) {
	// Dial a UDP connection to a single remote server.
	// Dialing UDP binds a local ephemeral port and locks the remote addr,
	// so reads will only accept packets from that server.
	conn, err := net.Dial("udp", server)
	if err != nil {
		return 0, fmt.Errorf("dial %s: %w", server, err)
	}
	defer conn.Close()

	// Set a read deadline so we don't block forever
	_ = conn.SetReadDeadline(time.Now().Add(timeout))

	// Send a small payload (any bytes are fine)
	msg := []byte("PING")
	start := time.Now()
	if _, err := conn.Write(msg); err != nil {
		return 0, fmt.Errorf("write: %w", err)
	}

	// Wait for a response
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return 0, fmt.Errorf("read: %w", err)
	}
	_ = n // you could check content == "PONG ..." if desired

	// Round-trip time measured purely on the client
	return time.Since(start), nil
}

func monitorServer(server string) {
	var s stats
	fmt.Printf("== Pinging %s (%d pings, timeout %v)\n", server, pingsPerServer, timeout)

	for i := 1; i <= pingsPerServer; i++ {
		s.sent++
		rtt, err := pingOnce(server)
		if err != nil {
			fmt.Printf("  #%d: timeout/error: %v\n", i, err)
		} else {
			s.received++
			s.sumRTT += rtt
			fmt.Printf("  #%d: reply in %v\n", i, rtt)
		}
		time.Sleep(interval)
	}

	// Compute stats
	lost := s.sent - s.received
	lossPct := float64(lost) / float64(s.sent) * 100
	var avg time.Duration
	if s.received > 0 {
		avg = s.sumRTT / time.Duration(s.received)
	}

	fmt.Printf("-- %s results: sent=%d recv=%d loss=%.0f%% avgRTT=%v\n\n",
		server, s.sent, s.received, lossPct, avg)
}

func main() {
	// Usage: go run udp_client.go 127.0.0.1:9001 [host2:port2 ...]
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run udp_client.go <host:port> [<host:port> ...]")
		return
	}

	for _, server := range os.Args[1:] {
		monitorServer(server)
	}
}
