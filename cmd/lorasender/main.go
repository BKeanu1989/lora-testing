package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
)

type UDPConnection struct {
	Conn *net.UDPConn
}

func NewUDPConnection(hostAndPort string) (*UDPConnection, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", hostAndPort)
	if err != nil {
		return nil, fmt.Errorf("resolving UDP address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, fmt.Errorf("dialing UDP: %w", err)
	}

	return &UDPConnection{Conn: conn}, nil
}

func usage() {
	fmt.Println(`Usage:
  udpsender send <host:port> <messages...>
  udpsender repl <host:port>

Examples:
  udpsender send localhost:42069 "hello;" "world;"
  echo "foo;" | udpsender repl localhost:42069
`)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 3 {
		usage()
	}

	cmd := os.Args[1]
	hostAndPort := os.Args[2]

	udpsender, err := NewUDPConnection(hostAndPort)
	if err != nil {
		log.Fatalf("Error setting up UDP sender: %v", err)
	}
	defer udpsender.Conn.Close()

	switch cmd {
	case "send":
		if len(os.Args) < 4 {
			fmt.Println("No messages provided")
			os.Exit(1)
		}
		fmt.Println("send: all args", os.Args)
		for _, msg := range os.Args[3:] {
			fmt.Printf("Sending (args): %s\n", msg)
			_, err := udpsender.Conn.Write([]byte(msg))
			if err != nil {
				log.Fatalf("Error sending message: %v", err)
			}
		}

	case "repl":
		fmt.Printf("Connected to %s. Type messages ending with ';'\n", hostAndPort)
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("> ")
			message, err := reader.ReadBytes(';')
			if err != nil {
				log.Fatalf("Error reading input: %v", err)
			}
			message = bytes.TrimRight(message, "\r\n")
			fmt.Printf("Sending (stdin): %s\n", message)

			_, err = udpsender.Conn.Write(message)
			if err != nil {
				log.Fatalf("Error sending message: %v", err)
			}
		}

	default:
		fmt.Println("Unknown command:", cmd)
		usage()
	}
}
