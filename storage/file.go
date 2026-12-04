package storage

import (
	shared "beeDB"
	"fmt"
	"os"
)

func CreateDB(filepath string) error {
	f, err := os.OpenFile(
		filepath,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	defer f.Close()

	if err = WriteHeader(f); err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	systemCatalogue := make([]byte, 4096)
	if _, err := f.WriteAt(systemCatalogue, shared.HeaderSize); err != nil {
		return fmt.Errorf("create database: init system catalogue page: %w", err)
	}

	return nil
}
