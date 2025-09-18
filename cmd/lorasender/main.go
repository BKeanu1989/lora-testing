package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"lora-test-messages/helpers"
	"os"
)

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
	lAda := NewLoraSenderAdapter("localhost:42069")

	fmt.Println(lAda)

	err := lAda.LibAdapter.SendRequestString("blub")
	if err != nil {
		log.Fatal("couldnnt send message")
	}
}

func mainProgramm() {
	fmt.Println("lorasender started")
	if len(os.Args) < 3 {
		usage()
	}

	cmd := os.Args[1]
	hostAndPort := os.Args[2]
	fmt.Println("os args", os.Args)
	udpsender, err := helpers.NewUDPConnection(hostAndPort)
	log.Fatal(hostAndPort)
	if err != nil {
		log.Fatalf("Error setting up UDP sender: (%s)\n args: %v\n\n -- %v", hostAndPort, os.Args,err)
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
