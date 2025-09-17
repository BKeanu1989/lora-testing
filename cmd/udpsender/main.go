package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
)

// WARNING
// USE
// nc -u -l 42069

type UDPSender struct {
	Conn *net.UDPConn

}

func NewUDPSender(host_and_port string) (*UDPSender, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", host_and_port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving UDP address: %v\n", err)
		return nil, err

	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error dialing UDP: %v\n", err)
		return nil, err
	}

	return &UDPSender{
		Conn: conn,
	}, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: ./udpsender host:port [stdin|args] <messages...>")
		os.Exit(1)
	}

	if os.Args[2] != "stdin" && os.Args[2] != "args" {
		fmt.Println(os.Args[2], "wrong usage")
		os.Exit(1)
	}

	switch mode := os.Args[2]; mode {
	case "args":
		fmt.Println("new way")
		
		break
	case "stdin":
		fmt.Println("old way")
		udpsender, err := NewUDPSender(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error dialing UDP: %v\n", err)
			os.Exit(1)
		}
		defer udpsender.Conn.Close()
	
		fmt.Printf("Sending to %s. Type your message and press Enter to send. Press Ctrl+C to exit.\n", os.Args[1])
	
		// scanner := bufio.NewScanner(os.Stdin)
		// for scanner.Scan() {
			//     line := scanner.Text()
			
			//     if line == "." {
				//         break
				//     }
				//     fmt.Println(line) // or do something else with line
				// }
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("> ")
			message, err := reader.ReadBytes(';')
			if err != nil {
				log.Fatalf("Error reading input: %v", err)
			}
			// message, err := reader.ReadString(';')
			message = bytes.TrimRight(message, "\r\n")
			fmt.Println( "message:" , message)
			// chmap[]
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
				os.Exit(1)
			}
	
			_, err = udpsender.Conn.Write([]byte(message))
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error sending message: %v\n", err)
				os.Exit(1)
			}
	
			fmt.Printf("Message sent: %s\n", message)
		}
		break
	default:
		log.Fatal("wtf")
	}

	return

	// udpAddr, err := net.ResolveUDPAddr("udp", os.Args[1])
	// if err != nil {
	// 	fmt.Fprintf(os.Stderr, "Error resolving UDP address: %v\n", err)
	// 	os.Exit(1)
	// }

	// conn, err := net.DialUDP("udp", nil, udpAddr)
}
