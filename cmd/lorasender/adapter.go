package main

import (
	"fmt"
	"lora-test-messages/helpers"
	"net"
)

type LoraSenderAdapter struct {
	ComdAdapter CmdAdapter
	LibAdapter *LibraryAdapter
	Options []string
}

type CmdAdapter struct{
	HostPort string
}
type LibraryAdapter struct{
	HostPort string
	Conn *net.UDPConn
	// Close func()
}

type LoraSender interface {
	// expects a string with header and co
	SendRequestString(string) error
// plain text message, (of a user)
	SendText(string) error
}




func NewLoraSenderAdapter(host_port string) *LoraSenderAdapter {
	v, err := helpers.NewRawUDPConnection(host_port)
	if err != nil {
		fmt.Println("upsi daisies")
	}

	return &LoraSenderAdapter{
		// ComdAdapter: CmdAdapter{},
		LibAdapter: &LibraryAdapter{host_port,
		v},
		Options: []string{host_port,},
	}
}

func (lAda *LoraSenderAdapter) InitCmdAdapater(localFilePath string) error {


	lAda.ComdAdapter = CmdAdapter{}

	return nil
}

func (c CmdAdapter) SendRequestString(s string) error {
	return nil
}

// plain text message, (of a user)
func (c CmdAdapter) SendText(s string) error {
	return nil
}

func (l *LibraryAdapter) SendRequestString(s string) error {
	fmt.Printf("\nnLibrary adapter called. with: %s\n", s)

	
	defer l.Conn.Close()

	fmt.Println("sending (arg): %s", s)
	_, err := l.Conn.Write([]byte(s))
	if err != nil {
		fmt.Println("couldnt write")
		return err
	}


	return nil
}


// plain text message, (of a user)
func (l *LibraryAdapter) SendText(s string) error {
	fmt.Printf("\nnLibrary adapter called. with: %s\n", s)

	
	defer l.Conn.Close()

	fmt.Println("sending (arg): %s", s)
	_, err := l.Conn.Write([]byte(s))
	if err != nil {
		fmt.Println("couldnt write")
		return err
	}


	return nil
}

