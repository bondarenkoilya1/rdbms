package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Action uint8

const maxPathLen = 4096

var (
	ErrInvalidPath          = errors.New("invalid path")
	ErrInvalidArgumentCount = errors.New("invalid argument count")
	ErrUnknownCommand       = errors.New("unknown command")
)

const man = `NAME
	rdbms – relational database management system

SYNOPSIS
	rdbms create <filepath>

COMMANDS
	create <filepath>
		Create a new database file.
		If specified without ".db" suffix, gains it

OPTIONS
	-h, --help	Display this help message.
`
const brief = `rdbms --help`

// main is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings
func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		usageError(ErrInvalidArgumentCount)
	}

	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			usageError(ErrInvalidArgumentCount)
		}
		fmt.Print(man)
		return
	case "create":
		handleCreate(args[1:])
	default:
		usageError(fmt.Errorf("%w: %q", ErrUnknownCommand, args[0]))
	}
}

func createDB(path string) error {
	if !strings.HasSuffix(path, ".db") {
		path += ".db"
	}

	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	return file.Close()
}

func handleCreate(args []string) {
	if len(args) != 1 {
		usageError(ErrInvalidArgumentCount)
	}

	path, err := parsePath(args[0])
	if err != nil {
		usageError(err)
	}

	if err := createDB(path); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create db: %v\n", err)
		os.Exit(1)
	}

	return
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

func usageError(err error) {
	fmt.Fprintln(os.Stderr, err)
	fmt.Fprintln(os.Stderr, brief)
	os.Exit(2)
}

//func write(path, content string) error {
//	file, err := os.OpenFile(
//		path,
//		os.O_WRONLY|os.O_CREATE|os.O_APPEND,
//		0644)
//	if err != nil {
//		return fmt.Errorf("open file: %w", err)
//	}
//	defer file.Close()
//
//	n, err := file.WriteString(content)
//	if err != nil {
//		return fmt.Errorf("write to file: %w", err)
//	}
//
//	if n != len(content) {
//		return io.ErrShortWrite
//	}
//
//	return nil
//}
