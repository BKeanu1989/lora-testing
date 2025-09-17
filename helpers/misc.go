package helpers

import (
	"crypto/sha256"
	"fmt"
)



func GetHash2(s any) []byte {
	switch v :=  s.(type) {
	default: 
		fmt.Println("never be here")
		
		break
	case []byte:
		h := sha256.New()
		h.Write(v)
		bs := h.Sum(nil)

		return bs
	case string:
		h := sha256.New()
		h.Write([]byte(v))
		bs := h.Sum(nil)

		return bs
	}

	return []byte{}
}