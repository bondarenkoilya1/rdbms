package cli

import (
	shared "beeDB"
	"encoding/binary"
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

	/*a
	  [0:8]    Magic bytes
	  [8:12]   Page size
	  [12:16]  Page count
	  [16:20]  System catalog root page
	  [20:512] Reserved
	*/
	buffer := make([]byte, 512)
	copy(buffer[0:8], "beeDB")
	binary.LittleEndian.PutUint32(buffer[8:12], shared.PageSize)
	binary.LittleEndian.PutUint32(buffer[12:16], 1)
	binary.LittleEndian.PutUint32(buffer[16:20], 0)
	file.Write(buffer)

	systemCatalogue := make([]byte, 4096)
	file.Write(systemCatalogue)

	return file.Close()
}
