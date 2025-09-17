package client

import (
	"io"
	"log"
	"lora-test-messages/helpers"
	"os"
	"strings"

	"github.com/google/uuid"
)

type Client struct {}

// this should be the complete message of a client
// gets split into multiple smaller chunks
func (c *Client) PrepareSend(s string) []helpers.LoraRequestMessage {
	stream := strings.NewReader(s)
	res := []helpers.LoraRequestMessage{}

	uuid:= uuid.NewString()
	reader := helpers.NewChunkedReader(stream, 40, uuid)

	io.Copy(os.Stdout, reader)

	for _, msg := range reader.RequestString {
		converted, err := helpers.ParseRequestStringUDPMessage(msg)
		if err != nil {
			log.Fatal("couldnt convert request tstring to message")
		}

		res = append(res, converted)
	}

	return res
}