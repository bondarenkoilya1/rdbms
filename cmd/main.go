package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type Action uint8

const maxPathLen = 4096

const (
	ActionExec Action = 1 << iota
	ActionWrite
	ActionRead
	actionMax = ActionExec | ActionWrite | ActionRead
)

var (
	ErrInvalidPath = errors.New("invalid path")
)

// this func is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings

/*
		Arguments:

	  - path: string
	  - action (what to do with the file?): single octal number
*/
func main() {
	if len(os.Args) < 3 {
		log.Fatalf("usage: %s <path> <action>", os.Args[0])
	}

	path, err := parsePath(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	action, err := parseAction(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	var s, sep string
	for i := 3; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}

	println(s)

	var content string
	switch action {
	case ActionWrite:
		if err = write(path, content); err != nil {
			log.Fatalf("write: %v", err)
		}
	default:
		return
	}
}

func write(path, content string) error {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_APPEND,
		0644)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	n, err := file.WriteString(content)
	if err != nil {
		return fmt.Errorf("write to file: %w", err)
	}

	if n != len(content) {
		return io.ErrShortWrite
	}

	return nil
}

func parsePath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("%w: path is empty", ErrInvalidPath)
	}

	if len(raw) > maxPathLen {
		return "", fmt.Errorf("%w: path is %d bytes, max is %d", ErrInvalidPath, len(raw), maxPathLen)
	}

	for _, r := range raw {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w: path containts control character %U", ErrInvalidPath, r)
		}
	}

	if os.IsPathSeparator(raw[len(raw)-1]) {
		return "", fmt.Errorf("%w: %q ends with a separator, expected a file name", ErrInvalidPath, raw)
	}

	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path of %q: %w", raw, err)
	}
	if len(abs) > maxPathLen {
		return "", fmt.Errorf("%w: absolute path is %d bytes, max is %d", ErrInvalidPath, len(abs), maxPathLen)
	}

	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		return "", fmt.Errorf("%w: %q is a directory, expected a file", ErrInvalidPath, abs)
	}

	return abs, nil
}

func parseAction(s string) (Action, error) {
	n, err := strconv.ParseUint(s, 8, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid action: %q: %v", s, err)
	}

	a := Action(n)

	if a == 0 || a > actionMax {
		return 0, fmt.Errorf("action %d out of range: must be 1..%d", a, actionMax)
	}

	return a, nil
}
