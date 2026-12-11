package db

import (
	"beeDB/storage"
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
		return err
	}
	success := false

	defer func() {
		f.Close()

		if !success {
			os.Remove(filepath)
		}
	}()

	if err = storage.WriteHeader(f); err != nil {
		return err
	}

	catalogPage := make([]byte, storage.PageSize-storage.PageHeaderSize)
	if err := storage.WritePage(
		f, 0,
		storage.PageHeader{Type: storage.PageCatalog, NextPage: storage.InvalidPageNumber},
		catalogPage,
	); err != nil {
		return fmt.Errorf("initialize catalog: %w", err)
	}

	success = true
	return nil
}
