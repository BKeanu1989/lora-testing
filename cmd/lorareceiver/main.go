package main

import (
	"fmt"
	// "lora-test-messages/db"
	"lora-test-messages/helpers"
	"net"
)





func example() {
	sb := helpers.NewStreamBuilder(0).
		Add(1).
		Add(2).
		Add(3).
		Close()

	fmt.Println("Built:", sb.Result()) // → Built: [1 2 3]
}


func main() {
    addr, _ := net.ResolveUDPAddr("udp", ":42069")
    conn, _ := net.ListenUDP("udp", addr)
    defer conn.Close()



    buf := make([]byte, 52)
	// data := db.NewLocalDb()
	// data.ChatChannels
	rcvMng := NewLoraReceiverManager(10)
	// defer close(rcvMng.Messages)
    for {
        n, remote, _ := conn.ReadFromUDP(buf)
		incMsg := string(buf[:n])
        fmt.Printf("From %s: %s\n", remote, incMsg)

		rcvMng.Add(incMsg)


		for {
			select {
			case message, ok := <-rcvMng.MessageChan:
				if !ok {
					return // channel closed
				}
				fmt.Println("message", message)
			case <-rcvMng.Done:
				fmt.Println("done")
				rcvMng.Close()
				return
			}
		}
    }
}