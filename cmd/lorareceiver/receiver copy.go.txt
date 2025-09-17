package main

import (
	"fmt"
	"sync"
)

type LoraReceiverManager struct {
	MessageChan chan string
	Body string
	Valid bool
	Data map[string]string
	CheckSum string
	Done chan struct{}
	mu sync.Mutex
}


func (l *LoraReceiverManager) IsValid() bool {

	// helpers.ParseRequestStringUDPMessage()
	
	return false
}

func NewLoraReceiverManager(buffer int) *LoraReceiverManager {
	rMng := &LoraReceiverManager{
		MessageChan: make(chan string, buffer),
		Data: make(map[string]string),
		// Done: make(chan struct{}),
	}

	go func() {
		for v := range rMng.MessageChan {
			rMng.mu.Lock()
			fmt.Println("TODO: read message", v)
			key := fmt.Sprintf("msg_%d", len(rMng.Data)+1)
			rMng.Data[key] = v
			rMng.mu.Unlock()

		}
	}()
	
	return rMng
}

func (l *LoraReceiverManager) Add(v string) {
    l.MessageChan <- v
    // select {
    // case <-l.Done:
    //     // ignore if closed
    // }
	// return l
}


func (l *LoraReceiverManager) Close() {
	// <-l.Done
	close(l.MessageChan)
	close(l.Done)
	// return l
}

func (l *LoraReceiverManager) Result() (map[string]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	// return a copy so caller doesn’t modify internal map
	result := make(map[string]string, len(l.Data))
	for k, v := range l.Data {
		result[k] = v
	}
	return result, nil
}