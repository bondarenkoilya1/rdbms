package main

import (
	shared "beeDB"
	"beeDB/cli"
	"fmt"
	"os"
)

// TODO: fill the file with header (magic bytes) on db creation

// main is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings
func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			shared.UsageError(shared.ErrInvalidArgumentCount)
		}
		fmt.Print(shared.Man)
		return
	case "create":
		cli.HandleCreate(args[1:])
	default:
		shared.UsageError(fmt.Errorf("%w: %q", shared.ErrUnknownCommand, args[0]))
	}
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
