package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

type Action uint8

const (
	ActionExec Action = 1 << iota
	ActionWrite
	ActionRead
)

// this func is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings

/*
		Arguments:

	  - path: string
	  - action (what to do with the file?): single octal number:
	    1 - e, 2 - w, 3 - ew, 4 - r, 5 - er, 6 - wr, 7 - ewr
*/
func main() {
	if len(os.Args) < 3 {
		log.Fatalf("usage: %s <path> <action>", os.Args[0])
	}

	// first argument
	path := os.Args[1]
	if path == "" {
		log.Fatalf("filepath was not specified")
	}

	// second argument
	action, err := parseAction(os.Args[2])

	// other arguments
	var s, sep string
	for i := 3; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}

	var content string
	if err = write(path, content); err != nil {
	}

	println(s)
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

func parseAction(s string) (Action, error) {
	n, err := strconv.ParseUint(s, 8, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid action: %q: %v", s, err)
	}

	a := Action(n)

	if a == 0 || a > 7 {
		return 0, fmt.Errorf("action %d out of range: must be 1..%d", a, 7)
	}

	if a != ActionWrite {
		return 0, fmt.Errorf("wrong action")
	}

	return a, nil
}
