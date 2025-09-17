package main

import "fmt"

type LoraReceiverManager struct {
	MessageChan chan string
	Body string
	Valid bool
	Data map[string]string
	CheckSum string
	Done chan struct{}
}


func (l *LoraReceiverManager) IsValid() bool {

	// helpers.ParseRequestStringUDPMessage()
	
	return false
}

func NewLoraReceiverManager(buffer int) *LoraReceiverManager {
	rMng := &LoraReceiverManager{
		MessageChan: make(chan string, buffer),
		Data: make(map[string]string),
		Done: make(chan struct{}),
	}

	go func() {
		for v := range rMng.MessageChan {
			fmt.Println("TODO: read message", v)
		}
	}()
	
	return rMng
}

func (l *LoraReceiverManager) Add(v string) *LoraReceiverManager {
	l.MessageChan <- v
	return l
}


func (l *LoraReceiverManager) Close() *LoraReceiverManager {
	close(l.MessageChan)
	<-l.Done
	close(l.Done)
	return l
}

func (l *LoraReceiverManager) Result() (string, error) {

	return l.Body, nil

}