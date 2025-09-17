package helpers

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func NewBinarySender(msgs []string) error {
	// build args: host, mode, then messages
	messageArgs := []string{"localhost:42069", "send"}
	for _, msg := range msgs {
		messageArgs = append(messageArgs, msg+";") // add semicolon so nc shows full message
		// messageArgs = append(messageArgs, msg+";") // add semicolon so nc shows full message
	}
	
	ex, err := os.Executable()
    if err != nil {
        panic(err)
    }
    exPath := filepath.Dir(ex)
    fmt.Println(exPath)
	localFilePath := "/Users/devkev/Learning/split-messages-lora-test/cmd/lorasender/lorasender"
	// os.
	if _, err := os.Stat(localFilePath); errors.Is(err, os.ErrNotExist) {
		log.Fatal("file executable does nott exist")
	}
	fmt.Println("localfilepath exists", localFilePath)
	cmd := exec.Command(localFilePath, messageArgs...)

	// os.di
	// capture stdout + stderr
	var stderrBuf bytes.Buffer
	// var stdoutBuf, stderrBuf bytes.Buffer
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe error: %w", err)
	}
	cmd.Stderr = &stderrBuf

	// start process
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start error: %w", err)
	}

	// read stdout
	scanner := bufio.NewScanner(stdoutPipe)
	for scanner.Scan() {
		fmt.Println("process says:", scanner.Text())
	}

	// wait
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("process error: %w\nstderr: %s", err, stderrBuf.String())
	}

	return nil
}