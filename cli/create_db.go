package cli

import (
	shared "beeDB"
	"beeDB/storage"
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

	if err := storage.CreateDB(filepath); err != nil {
		slog.Error("failed to create database",
			"path", filepath,
			"error", err,
		)
		os.Exit(1)
	}

	slog.Info("database created", "path", filepath)
}
