package helpers

import (
	"fmt"
	"testing"
)

func TestParseUDPMessage(t *testing.T) {
	rawMessages := []string{
		`Part: 1 Total: -1 Done: 0
UUID:13f3413c-029d-464d-94d0-181cf65c751d
hello das ist ein 
test. wir müssen einnen ganz b
;`,
		`Part: 2 Total: -1 Done: 0
UUID:27c2e36d-a796-4a9c-9cd1-8a6703cd16a5
estimmten bytes wert überschreiten.



a

letzter
;`,
	}

	var parsedMessages []LoraRequestMessage

	for _, raw := range rawMessages {
		msg, err := ParseRequestStringUDPMessage(raw)
		if err != nil {
			fmt.Println("Error parsing message:", err)
			continue
		}
		parsedMessages = append(parsedMessages, msg)
	}

	// Print result
	for _, m := range parsedMessages {
		fmt.Printf("ID: %s\nPart: %d/%d\nMessage:\n%s\n---\n", m.ID, m.Header.ContentPart, m.Header.ContentTotal, m.Message)
	}

	for _, m := range parsedMessages {

		t.Fatalf("%s",m)
	}
	
}
