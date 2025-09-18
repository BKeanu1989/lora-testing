package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"lora-test-messages/helpers"
	"math"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
)

const inputMessage = "message.txt"
const maxSizeBytes = 45

func main() {
	// fmt.Println("hello world")
	f, err := os.Open(inputMessage)
	if err != nil {
		log.Fatalf("couldn't open %s", inputMessage)
	}
	defer f.Close()

	fmt.Println("reading data from ", inputMessage)
	fmt.Println("=======")

	// liCh := getLinesChannel(f)
	uid := uuid.NewString()
	foo := helpers.NewChunkedReader(f, maxSizeBytes, uid)

	// mes := ""
	// need to copy to initiate read of buffer
	io.Copy(os.Stdout, foo)


	fmt.Println("----Combined")
	fmt.Println(foo.RequestString)
	
	ctx := context.TODO()
	context.WithTimeout(ctx, time.Duration(time.Second * 15))
	// cmsgs := []helpers.LoraRequestMessage{}
	// for _, mes := range foo.RequestString {
		// fmt.Println("read: ", i, mes)
		// converted, err := helpers.ParseRequestStringUDPMessage(mes)
		// if err != nil {
		// 	log.Fatal("cannot convert",err)
		// }
	
		// cmsgs = append(cmsgs, converted)
	// }
	

	// for i, v := range cmsgs {
	// 	fmt.Printf("\n---\nindex: %d, v: %s\n---\n", i, v)
	// }
	
	// helpers.NewBinarySender(foo.RequestString)
	for _, v := range foo.RequestString {
		ada := helpers.NewLoraSenderAdapter("localhost:42069")
		fmt.Println(len(v))
		err := ada.LibAdapter.SendRequestString(v)
		if err != nil {
			log.Fatal("couldlnt send message")
		}
		defer ada.LibAdapter.Conn.Close()
	}

	

	select {
	case <-time.After(10 * time.Second):
		fmt.Printf("bye bye\n")
	case <-ctx.Done():
	}
	err = ctx.Err()
	fmt.Println("context err:", err)
}

type UDPSender struct {
	Cmd *exec.Cmd
}


func (udps *UDPSender) Send(msg []helpers.LoraRequestMessage) error {

	return nil
}

func _testBinary(mes []helpers.LoraRequestMessage) {
	cmd := exec.Command("./cmd/udpsender/main", []string{"localhost:42069"}...)
	
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Fatal(err)
	}

	// Get stdout pipe (to read FROM the child)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}

	// Reader for child stdout
	reader := bufio.NewScanner(stdout)
	go func() {
		for reader.Scan() {
			fmt.Println("process says:", reader.Text())
		}
	}()

	for _, v := range mes {
		fmt.Fprintln(stdin, v)
	}

	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
}
	

func _getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)
	go func() {
		defer f.Close()
		defer close(lines)
		currentLineContents := ""
		for {
			b := make([]byte, maxSizeBytes, maxSizeBytes)
			n, err := f.Read(b)
			if err != nil {
				if currentLineContents != "" {
					lines <- currentLineContents
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				return
			}
			str := string(b[:n])
			parts := strings.Split(str, "\n")
			for i := 0; i < len(parts)-1; i++ {
				lines <- fmt.Sprintf("%s%s", currentLineContents, parts[i])
				currentLineContents = ""
			}
			currentLineContents += parts[len(parts)-1]
		}
	}()
	return lines
}

func _getRequestMessageFromString(f io.ReadCloser) <-chan helpers.LoraRequestMessage {

	messages := make(chan helpers.LoraRequestMessage)
	lines := make(chan string)
	go func() {
		defer f.Close()
		defer close(messages)

		currentMessage := ""
		for {
			b := make([]byte, maxSizeBytes, maxSizeBytes)
			n, err := f.Read(b)
			if err != nil {
				if currentMessage != "" {
					lines <- currentMessage
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				return
			}
			str := string(b[:n])
			parts := strings.Split(str, ";")
			for i := 0; i < len(parts)-1; i++ {
				lines <- fmt.Sprintf("%s%s", currentMessage, parts[i])
				currentMessage = ""
			}
			currentMessage += parts[len(parts)-1]
		}
			 
	}()
	for v := range lines {
		fmt.Println("line", v)
	}
	return messages
}


func _prepareMessages(s string) []helpers.LoraRequestMessage {
	size := len(s)

	bs := helpers.GetHash2(s)
	// fmt.Println("file contents hash", h)
	var requestMessages []helpers.LoraRequestMessage
	if size > maxSizeBytes {
		x := math.Ceil(float64(size) / float64(maxSizeBytes))
		t := make([]string, int(x))

		for i, _ := range t {
			fiInd := (i) * maxSizeBytes
			laInd := (i + 1) * maxSizeBytes 
			if laInd >= size {
				laInd = size
			} 
			r := s[fiInd:laInd]
			t[i] = r
		}

		for i,  v := range t {
			req := helpers.LoraRequestMessage{
				Header: helpers.LoraHeader{
					ContentPart: i + 1,
					ContentTotal: len(t),
					// ContentPart: i,
					// RequestLine: "",
				},
				Message: v,
				CheckSum: bs,
			}
			requestMessages = append(requestMessages, req)

		}
	}

	return requestMessages
}

func getHash(s string) []byte {
	h := sha256.New()
	h.Write([]byte(s))
	bs := h.Sum(nil)

	return bs
}
