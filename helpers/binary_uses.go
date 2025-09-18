package helpers

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
)

func NewBinarySender(msgs []string) error {
	// build args: host, mode, then messages
	messageArgs := []string{"localhost:42069", "send"}
	for _, msg := range msgs {
		messageArgs = append(messageArgs, msg+";") // add semicolon so nc shows full message
		// messageArgs = append(messageArgs, msg+";") // add semicolon so nc shows full message
	}
	
	// ex, err := os.Executable()
    // if err != nil {
    //     panic(err)
    // }
    // exPath := filepath.Dir(ex)
    // fmt.Println(exPath)
	localFilePath := "/Users/devkev/Learning/split-messages-lora-test/cmd/lorasender/lorasender"
	// os.
	if _, err := os.Stat(localFilePath); errors.Is(err, os.ErrNotExist) {
		log.Fatal("file executable does nott exist")
	}
	// fmt.Println("localfilepath exists", localFilePath)
	cmd := exec.Command(localFilePath, messageArgs...)

	// capture stdout and stderr
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe error: %w", err)
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe error: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start error: %w", err)
	}

	// read stdout in a goroutine
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			fmt.Println("stdout:", scanner.Text())
		}
	}()

	// read stderr in a goroutine
	var stderrBuf bytes.Buffer
	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		for scanner.Scan() {
			text := scanner.Text()
			stderrBuf.WriteString(text + "\n")
			fmt.Println("stderr:", text)
		}
	}()

	// wait for process to finish
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("process exited with error: %w\nstderr: %s", err, stderrBuf.String())
	}

	return nil
}