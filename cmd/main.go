package main

import (
	"errors"
	"fmt"
	"io"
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
	ErrInvalidPath          = errors.New("invalid path")
	ErrInvalidArgumentCount = errors.New("invalid argument count")
)

const man = `NAME
	rdbms – relational database management system

SYNOPSIS
	rdbms <filepath> <action>

DESCRIPTION
	Actions are represented by a number in range (1..7).
	1 – Execute
	2 – Write
	4 – Read
	
	Actions can be combined. For example, 3 means
	Execute and Write.

OPTIONS
	-h, --help	Display this help message.
`
const brief = `usage: rdbms <filepath> <action>`

// main is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings
func main() {
	args := os.Args[1:]

	needHelp := len(args) == 1 && (args[0] == "-h" || args[0] == "--help")
	if needHelp {
		fmt.Print(man)
		return
	}
	if len(args) != 2 {
		usageError(ErrInvalidArgumentCount)
	}

	path, err := parsePath(args[0])
	if err != nil {
		usageError(err)
	}
	action, err := parseAction(args[1])
	if err != nil {
		usageError(err)
	}

	var content string
	switch action {
	case ActionWrite:
		if err = write(path, content); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v", err)
			os.Exit(1)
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
	n, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid action: %q: %w", s, err)
	}

	a := Action(n)

	if a == 0 || a > actionMax {
		return 0, fmt.Errorf("action %d out of range: must be 1..%d", a, actionMax)
	}

	return a, nil
}

func usageError(err error) {
	fmt.Fprintln(os.Stderr, err)
	fmt.Fprintln(os.Stderr, brief)
	os.Exit(2)
}
