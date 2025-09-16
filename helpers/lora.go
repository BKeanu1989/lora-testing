package helpers

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)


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
	if num := lrm.Finished; lrm.Finished == false {
		fmt.Println("", num)
		fi = "0"

	} else {
		fi = "1"
	}
	return fmt.Sprintf("\n%s Done: %s\r\nUUID:%s\n%s\r\n;", lrm.Header, fi,lrm.ID, lrm.Message)
}


// print 
func (lh LoraHeader) String() string {
	return fmt.Sprintf("Part: %d Total: %d", lh.ContentPart,lh.ContentTotal)
}

func parseUDPMessage(msg string) (LoraRequestMessage, error) {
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