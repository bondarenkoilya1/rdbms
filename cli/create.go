package cli

import (
	shared "beeDB"
	"fmt"
	"os"
	"strings"
)

func HandleCreate(args []string) {
	if len(args) != 1 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	path, err := shared.ParsePath(args[0])
	if err != nil {
		shared.UsageError(err)
	}

	if err := createDB(path); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create db: %v\n", err)
		os.Exit(1)
	}

	return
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
