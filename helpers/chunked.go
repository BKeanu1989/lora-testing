package helpers

import (
	"errors"
	"fmt"
	"io"
	"strings"
)


type ChunkedReader struct {
    src   io.Reader
    buf   []byte
    size  int
    total int
    part  int
    hash  []byte
    done  bool
	uuid string
	RequestString []string
	body []byte
}

func NewChunkedReader(src io.Reader, size int, uuid string) *ChunkedReader {
    return &ChunkedReader{
        src:  src,
        buf:  make([]byte, 40),
        size: size,
		uuid: uuid,
		RequestString: make([]string, 0),
		body: make([]byte, 0),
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
	// TODO: this check leads to a hang
	// if errors.Is(err, io.EOF) {
	// 	return 0, nil
	// }

    cr.part++
    msg := LoraRequestMessage{
        Header: LoraHeader{
            ContentPart:  cr.part,
            ContentTotal: -1, // fill later if you know
        },
        Message:  string(cr.buf[:n]),
		ID: cr.uuid,
        CheckSum: cr.hash,
        Finished: errors.Is(err, io.EOF),
    }

	// if !errors.Is(err, io.EOF) {
		cr.RequestString = append(cr.RequestString, msg.String())
		cr.body = append(cr.body, cr.buf[:n]...)
	// }

    out := []byte(msg.String())
    copied := copy(p, out)

    if errors.Is(err, io.EOF) {
        cr.done = true

		for i := range cr.RequestString {
			cr.RequestString[i] = strings.Replace(cr.RequestString[i], "Total: -1", fmt.Sprintf("Total: %d", len(cr.RequestString)), 1)
			cr.hash = GetHash2(cr.body)
		}

    }
    return copied, nil
}

func (cr *ChunkedReader) Body() []byte {
	return cr.body
}

func ChunkedMessages(r io.Reader, size int) ([]string, error) {
    var messages []string
    requestMessages := make([]LoraRequestMessage, 0)
    buf := make([]byte, size)
    part := 0

    for {
        n, err := r.Read(buf)
        if n > 0 {
            part++
            msg := LoraRequestMessage{
                Header: LoraHeader{
                    ContentPart:  part,
                    ContentTotal: -1, // you can fill this in later
                },
                Message:  string(buf[:n]),
                Finished: false,
            }
			requestMessages = append(requestMessages, msg)
            messages = append(messages, msg.String())
        }
        if errors.Is(err, io.EOF) {
            if len(messages) > 0 {
                // mark the last one as Finished
                last := messages[len(messages)-1]
                last = strings.Replace(last, "Done: 0", "Done: 1", 1)
                messages[len(messages)-1] = last
            }
            break
        }
        if err != nil {
            return nil, err
        }
    }

	transformedMsg := []string{}
	for i := range requestMessages {
		requestMessages[i].Header.ContentTotal = len(requestMessages)
		fmt.Println("request message now should e updated total", requestMessages[i])
		transformedMsg = append(transformedMsg, requestMessages[i].String())
	}




    return transformedMsg, nil
}
