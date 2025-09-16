package helpers

import (
	"errors"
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
	Combined []string
}

func NewChunkedReader(src io.Reader, size int, uuid string) *ChunkedReader {
    return &ChunkedReader{
        src:  src,
        buf:  make([]byte, 50),
        size: size,
		uuid: uuid,
		Combined: make([]string, 0),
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

	if !errors.Is(err, io.EOF) {
		cr.Combined = append(cr.Combined, msg.String())
	}

    out := []byte(msg.String())
    copied := copy(p, out)

    if errors.Is(err, io.EOF) {
        cr.done = true
		// remove lastt part
		// so called done
		// cr.Combined = cr.Combined[0:len(cr.Combined)]
    }
    return copied, nil
}

func ChunkedMessages(r io.Reader, size int) ([]string, error) {
    var messages []string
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
    return messages, nil
}
