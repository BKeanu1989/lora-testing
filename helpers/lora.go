package helpers

import "fmt"


type  LoraRequestMessage struct {
	// req http.Request
	ID string
	Message string
	Header LoraHeader
	Finished bool
	CheckSum []byte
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

type LoraHeader struct {
	ContentPart int
	ContentTotal int
	// RequestLine string
}

// print 
func (lh LoraHeader) String() string {
	return fmt.Sprintf("Part: %d Total: %d", lh.ContentPart,lh.ContentTotal)
}