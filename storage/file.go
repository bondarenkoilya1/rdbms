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
		return err
	}
	success := false

	defer func() {
		f.Close()

		if !success {
			os.Remove(filepath)
		}
	}()

	if err = WriteHeader(f); err != nil {
		return err
	}

	catalogPage := make([]byte, shared.PageSize-PageHeaderSize)
	if err := WritePage(
		f, 0,
		PageHeader{Type: PageCatalog, NextPage: InvalidPageNumber},
		catalogPage,
	); err != nil {
		return fmt.Errorf("initialize catalog: %w", err)
	}

	success = true
	return nil
}
