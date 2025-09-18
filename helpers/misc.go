package helpers

import (
	"crypto/sha256"
	"fmt"
	"net"
)



func GetHash2(s any) []byte {
	switch v :=  s.(type) {
	default: 
		fmt.Println("never be here")
		
		break
	case []byte:
		h := sha256.New()
		h.Write(v)
		bs := h.Sum(nil)

		return bs
	case string:
		h := sha256.New()
		h.Write([]byte(v))
		bs := h.Sum(nil)

		return bs
	}

	return []byte{}
}

type UDPConnection struct {
	Conn *net.UDPConn
}

func NewRawUDPConnection(hostport string) (*net.UDPConn, error) {
		udpAddr, err := net.ResolveUDPAddr("udp", hostport)
	if err != nil {
		return nil, fmt.Errorf("resolving UDP address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, fmt.Errorf("dialing UDP: %w", err)
	}

	return conn, nil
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


type StreamBuilder struct {
	ch    chan int
	done  chan struct{}
	final []int
}

// NewStreamBuilder creates the builder with buffered/unbuffered channel
func NewStreamBuilder(buffer int) *StreamBuilder {
	sb := &StreamBuilder{
		ch:   make(chan int, buffer),
		done: make(chan struct{}),
	}
	// Start a consumer goroutine
	go func() {
		for v := range sb.ch {
			sb.final = append(sb.final, v)
		}
		close(sb.done)
	}()
	return sb
}

// Add pushes a value into the stream
func (sb *StreamBuilder) Add(v int) *StreamBuilder {
	sb.ch <- v
	return sb
}

// Close closes the input and waits for completion
func (sb *StreamBuilder) Close() *StreamBuilder {
	close(sb.ch)
	<-sb.done
	return sb
}

// Result returns the built slice
func (sb *StreamBuilder) Result() []int {
	return sb.final
}


func example() {
	sb := NewStreamBuilder(0).
		Add(1).
		Add(2).
		Add(3).
		Close()

	fmt.Println("Built:", sb.Result()) // → Built: [1 2 3]
}
