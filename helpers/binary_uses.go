package helpers

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
)

func NewBinarySender(msgs []string) error {
	// build args: host, mode, then messages
	messageArgs := []string{"localhost:42069", "send"}
	for _, msg := range msgs {
		messageArgs = append(messageArgs, msg+";") // add semicolon so nc shows full message
	}

	cmd := exec.Command("../lorasender", messageArgs...)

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