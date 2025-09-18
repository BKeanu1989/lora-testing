package helpers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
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
	v, err := NewRawUDPConnection(host_port)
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

func (l *LibraryAdapter) SendRequestString(s string) (error) {
	fmt.Printf("\nnLibrary adapter called. with: %s\n", s)
	reader := strings.NewReader(s)


	buf := make([]byte, 40)
	
	for i := 0; i < 2; i++{
		
		n, err := reader.Read(buf)
			if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if err != nil {
			if err != io.EOF {
				fmt.Println("read error")
				return err
			}
			break
			// return nil
		}
		fmt.Printf("sending (arg): %s, %d\n", string(buf[:n]),n)

		fmt.Println("sending (arg): %s", s)
		_, err = l.Conn.Write(buf[:n])
		// _, err := l.Conn.Write([]byte(s))
		if err != nil {
			fmt.Println("couldnt write")
			return err
		}

	}

	// defer l.Conn.Close()

	// fmt.Println("sending (arg): %s", s)
	// _, err = l.Conn.Write([]byte(s))
	// // _, err := l.Conn.Write([]byte(s))
	// if err != nil {
	// 	fmt.Println("couldnt write")
	// 	return err
	// }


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



type  LoraRequestMessage struct {
	// req http.Request
	ID string
	Message string
	Header LoraHeader
	Finished bool
	CheckSum []byte
}


type LoraHeader struct {
	ContentPart int
	ContentTotal int
	// RequestLine string
}

func (lrm LoraRequestMessage) String() string {
	fi := ""
	if lrm.Finished == false {
		fi = "0"

	} else {
		fi = "1"
	}
	return fmt.Sprintf("%s Done: %s\r\nUUID:%s\n%s\r\n;", lrm.Header, fi,lrm.ID, lrm.Message)
}


// print 
func (lh LoraHeader) String() string {
	return fmt.Sprintf("Part: %d Total: %d", lh.ContentPart,lh.ContentTotal)
}


func NewUDPSender(msgs []LoraRequestMessage) (error) {
	messageArgs := []string{"localhost:42069", "args"}

	for _, msg := range msgs {
		messageArgs = append(messageArgs, msg.String())
	}
	cmd := exec.Command("./cmd/udpsender/main", messageArgs...)
	// cmd := exec.Command("./cmd/udpsender/main", messageArgs...)
	
		var stdoutBuf, stderrBuf bytes.Buffer
	// stdoutPipe, err := cmd.StdoutPipe()
	// if err != nil {
	// 	return fmt.Errorf("stdout pipe error: %w", err)
	// }
	cmd.Stderr = &stderrBuf

	// start process
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start error: %w", err)
	}

	// read stdout asynchronously
	// scanner := bufio.NewScanner(stdoutPipe)
	// go func() {
	// 	for scanner.Scan() {
	// 		line := scanner.Text()
	// 		stdoutBuf.WriteString(line + "\n")
	// 		fmt.Println("process says:", line)
	// 	}
	// }()

	// wait for process to finish
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("process error: %w\nstderr: %s", err, stderrBuf.String())
	}

	// you can now use stdoutBuf.String()
	fmt.Println("all output:\n", stdoutBuf.String())

	return nil
}


func ParseRequestStringUDPMessage(msg string) (LoraRequestMessage, error) {
	var loraMsg LoraRequestMessage

	// Regex for Part and Total
	headerRegex := regexp.MustCompile(`Part:\s*(\d+)\s+Total:\s*(-?\d+)`)
	headerMatch := headerRegex.FindStringSubmatch(msg)
	if len(headerMatch) < 3 {
		return loraMsg, fmt.Errorf("failed to parse header")
	}
	part, _ := strconv.Atoi(headerMatch[1])
	total, _ := strconv.Atoi(headerMatch[2])
	loraMsg.Header = LoraHeader{
		ContentPart:  part,
		ContentTotal: total,
	}

	// Regex for UUID
	uuidRegex := regexp.MustCompile(`UUID:([0-9a-fA-F-]+)`)
	uuidMatch := uuidRegex.FindStringSubmatch(msg)
	if len(uuidMatch) < 2 {
		return loraMsg, fmt.Errorf("failed to parse UUID")
	}
	loraMsg.ID = uuidMatch[1]

	// Extract message body (everything after UUID until the last semicolon)
	parts := strings.SplitN(msg, loraMsg.ID, 2)
	if len(parts) < 2 {
		return loraMsg, fmt.Errorf("message body not found")
	}
	body := parts[1]
	body = strings.TrimSpace(body)
	// Remove everything after the last semicolon
	if idx := strings.LastIndex(body, ";"); idx != -1 {
		body = body[:idx]
	}
	loraMsg.Message = strings.TrimSpace(body)

	// Optionally set Finished if Total is reached (or Done)
	loraMsg.Finished = total != -1 && part == total

	return loraMsg, nil
}