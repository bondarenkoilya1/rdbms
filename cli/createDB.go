package cli

import (
	shared "beeDB"
	"beeDB/storage"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func HandleCreateDB(args []string) {
	if len(args) != 1 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	filepath, err := shared.ParsePath(args[0])
	if err != nil {
		shared.UsageError(err)
	}

	if !strings.HasSuffix(filepath, ".db") {
		filepath += ".db"
	}

	if err := createDB(filepath); err != nil {
		slog.Error("failed to create database",
			"path", filepath,
			"error", err,
		)
		os.Exit(1)
	}

	slog.Info("database created", "path", filepath)
}

func createDB(filepath string) error {
	file, err := os.OpenFile(
		filepath,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	defer file.Close()

	if err = storage.WriteHeader(file); err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	systemCatalogue := make([]byte, 4096)
	if _, err := file.WriteAt(systemCatalogue, shared.HeaderSize); err != nil {
		return fmt.Errorf("create database: init system catalogue page: %w", err)
	}

	return nil
}
