package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	addr, _ := net.ResolveUDPAddr("udp", ":42069")
	conn, _ := net.ListenUDP("udp", addr)
	defer conn.Close()

	rcvMng := NewLoraReceiverManager(10)

	// handle Ctrl+C shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nShutting down...")
		rcvMng.Close()

		results, _ := rcvMng.Result()
		fmt.Println("Final collected messages:", results)
		os.Exit(0)
	}()

	// main UDP receive loop
	for {
		buf := make([]byte, 52)
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}

		incMsg := string(buf[:n])
		fmt.Printf("From %s: %s\n", remote, incMsg)

		// push into manager
		rcvMng.Add(incMsg)
	}
}
