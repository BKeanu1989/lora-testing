package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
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
	foo := NewChunkedReader(f, maxSizeBytes, uuid.NewString())
	
	
	
	mes := ""
	io.Copy(os.Stdout, foo)
	// for line := range foo {
		// 	fmt.Println("read: ", line)
		// 	// mes += line + "\n"
		// }
		
		reqs := prepareMessages(mes)
		
		testBinary(reqs)
		
		
		ctx := context.TODO()
		context.WithTimeout(ctx, time.Duration(time.Second * 15))
		select {
		case <-time.After(10 * time.Second):
			fmt.Printf("hello\n")
		case <-ctx.Done():
		}
		err = ctx.Err()
		fmt.Println("context err:", err)
	
	// testBinary()
}

func testBinary(mes []LoraRequestMessage) {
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
		fmt.Fprintln(stdin, "test message stdin")
		fmt.Fprintln(stdin, v)
		// foo := strings.NewReader(v.String())
		// getRequestMessageFromString(foo)
	}

	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
}
	

func getLinesChannel(f io.ReadCloser) <-chan string {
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

func _getRequestMessageFromString(f io.ReadCloser) <-chan LoraRequestMessage {

	messages := make(chan LoraRequestMessage)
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

type  LoraRequestMessage struct {
	// req http.Request
	ID string
	Message string
	Header LoraHeader
	Finished bool
	CheckSum []byte
}

type ChunkedReader struct {
    src   io.Reader
    buf   []byte
    size  int
    total int
    part  int
    hash  []byte
    done  bool
	uuid string
}

func NewChunkedReader(src io.Reader, size int, uuid string) *ChunkedReader {
    return &ChunkedReader{
        src:  src,
        buf:  make([]byte, size),
        size: size,
		uuid: uuid,

    }
}

func (cr *ChunkedReader) Read(p []byte) (int, error) {
    if cr.done {
        return 0, io.EOF
    }

    n, err := cr.src.Read(cr.buf)
    if err != nil && !errors.Is(err, io.EOF) {
        return 0, err
    }

    cr.part++
    msg := LoraRequestMessage{
        Header: LoraHeader{
            ContentPart:  cr.part,
            ContentTotal: -1, // fill later if you know
        },
        Message:  string(cr.buf[:n]),
		ID: uuid.NewString(),
        CheckSum: cr.hash,
        Finished: errors.Is(err, io.EOF),
    }

    out := []byte(msg.String())
    copied := copy(p, out)

    if errors.Is(err, io.EOF) {
        cr.done = true
    }
    return copied, nil
}


func (lrm LoraRequestMessage) String() string {
	fi := ""
	if num := lrm.Finished; lrm.Finished == false {
		fmt.Println("", num)
		fi = "0"

	} else {
		fi = "1"
	}
	return fmt.Sprintf("\n%s Done: %s\r\n%s\r\n;", lrm.Header, fi, lrm.Message)
}

type LoraHeader struct {
	ContentPart int
	ContentTotal int
	// RequestLine string
}

// print 
func (lh LoraHeader) String() string {
	return fmt.Sprintf("Part: %d Total: %d", lh.ContentPart,lh.ContentTotal)
}

func prepareMessages(s string) []LoraRequestMessage {
	size := len(s)

	bs := getHash(s)
	// fmt.Println("file contents hash", h)
	var requestMessages []LoraRequestMessage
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
			req := LoraRequestMessage{
				Header: LoraHeader{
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

