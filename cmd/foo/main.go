package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"lora-test-messages/helpers"
	"os"
	"strings"
)

func main() {
	var input string

	// Check if there's data coming from stdin (pipe or redirect)
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		// stdin is not a terminal → read from stdin
		bytes, err := io.ReadAll(os.Stdin)
		if err != nil {
			panic(err)
		}
		input = string(bytes)

		fmt.Println("old way")

		
		
		// helpers.NewChunkedReader()
		udpsender, err := helpers.NewUDPSender(os.Args[1])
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
	} else {
		// stdin is a terminal → read from args
		if len(os.Args) > 1 {
			input = strings.Join(os.Args[1:], " ")
		} else {
			fmt.Println("Usage:")
			fmt.Println("  echo 'text' | mycli")
			fmt.Println("  mycli some text here")
			return
		}
	}

	// Normalize line endings (optional)
	input = strings.TrimRight(input, "\r\n")

	fmt.Println("Got input:")
	fmt.Println(input)
}
