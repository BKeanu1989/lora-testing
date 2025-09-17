package helpers

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestChunkedMessages(t *testing.T) {
	ti := strings.NewReader(`Part: 1 Total: -1 Done: 0
UUID:13f3413c-029d-464d-94d0-181cf65c751d
hello das ist ein 
test. wir müssen einnen ganz b
;\nPart: 2 Total: -1 Done: 0
UUID:27c2e36d-a796-4a9c-9cd1-8a6703cd16a5
estimmten bytes wert überschreiten.



a

letzter
;`)

	content, err := io.ReadAll(ti)
	lbub, err := ParseRequestStringUDPMessage(string(content))
	if err != nil {
		t.Fatal("chunked messages failed")
	}

	fmt.Println(lbub)

		t.Fatal("chunked messages failed")

}