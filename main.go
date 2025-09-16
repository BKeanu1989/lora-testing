package main

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os/exec"
	"strings"
)

const inputMessage = "message.txt"
const maxSizeBytes = 45

func main() {
	// fmt.Println("hello world")
	// f, err := os.Open(inputMessage)
	// if err != nil {
	// 	log.Fatalf("couldn't open %s", inputMessage)
	// }
	// defer f.Close()

	// fmt.Println("reading data from ", inputMessage)
	// fmt.Println("=======")

	// liCh := getLinesChannel(f)

	// mes := ""
	// for line := range liCh {
	// 	fmt.Println("read: ", line)
	// 	mes += line + "\n"
	// }

	// sendMessage(mes)


	
	// ctx := context.TODO()
	// context.WithTimeout(ctx, time.Duration(time.Second * 15))
	// select {
	// case <-time.After(10 * time.Second):
	// 	fmt.Printf("hello\n")
	// case <-ctx.Done():
	// }

	// err = ctx.Err()
	// fmt.Println("context err:", err)


	
	testBinary()
}

func testBinary() {
	// var stdout bytes.Buffer
	// var stderr bytes.Buffer
	

	cmd := exec.Command("./cmd/udpsender/main", []string{"localhost:42069", "test?"}...)
	
	// cmd.Stdout = &stdout
	// cmd.Stderr = &stderr
	// if err := cmd.Run(); err != nil {
		// 	fmt.Println("stdout:", stdout.String())
		// 	fmt.Println("stderr:", stderr.String())
		// 	log.Fatal("error",err)
		// }
		
	// Get stdin pipe (to write TO the child)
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
				fmt.Println("child says:", reader.Text())
			}
		}()
	
		// Write to child stdin
		fmt.Fprintln(stdin, "hello from parent")
		fmt.Fprintln(stdin, "another line")
	
		// Optional: close stdin if you’re done writing
		// stdin.Close()
	
		// Wait for process to exit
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
			b := make([]byte, 8, 8)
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

type  LoraRequestMessage struct {
	// req http.Request
	Message string
	Header LoraHeader
	Finished bool
	CheckSum []byte
}


func (lrm LoraRequestMessage) String() string {
	fi := ""
	if num := lrm.Finished; lrm.Finished == false {
		fmt.Println("haaa", num)
	} else {
		fmt.Println(";EEE")
	}
	return fmt.Sprintf("%s Done: %s\r\n%s\n", lrm.Header, fi, lrm.Message)
}

type LoraHeader struct {
	ContentPart int
	ContentTotal int
	// RequestLine string
}

// print 
func (lh LoraHeader) String() string {
	return fmt.Sprintf("Part: %d Total: %d\n", lh.ContentPart, lh.ContentTotal)
}

func sendMessage(s string) {
	size := len(s)

	bs := getHash(s)
	// fmt.Println("file contents hash", h)
	fmt.Printf("%x\n", bs)



	fmt.Printf("message: %s\nsize: %d\n", s, size)

	if size > maxSizeBytes {
		fmt.Println("TODO: split message", maxSizeBytes)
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

		fmt.Println("result of splitting", t)

		// TODO move this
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
			fmt.Printf("\nmeine message\n%v\n", req)


		}
	}
}

func getHash(s string) []byte {
	h := sha256.New()
	h.Write([]byte(s))
	bs := h.Sum(nil)

	return bs
}

func receiveMessage(o io.Reader) {

}