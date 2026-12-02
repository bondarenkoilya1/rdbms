package cli

import (
	shared "beeDB"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func HandleCreateDB(args []string) {
	if len(args) != 1 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	path, err := shared.ParsePath(args[0])
	if err != nil {
		shared.UsageError(err)
	}

	if !strings.HasSuffix(path, ".db") {
		path += ".db"
	}

	if err := createDB(path); err != nil {
		slog.Error("failed to create database",
			"path", path,
			"error", err,
		)
		os.Exit(1)
	}

	slog.Info("database created", "path", path)
}

func createDB(path string) error {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	return file.Close()
}
