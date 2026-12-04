package storage

import (
	shared "beeDB"
	"fmt"
	"os"
)

func PageOffset(id shared.PageID) int64 {
	return shared.HeaderSize + shared.PageSize*int64(id)
}

func ReadPage(f *os.File, id shared.PageID) ([]byte, error) {
	buffer := make([]byte, shared.PageSize)

	if _, err := f.ReadAt(buffer, PageOffset(id)); err != nil {
		return nil, fmt.Errorf("read page %d: %w", id, err)
	}

	return buffer, nil
}

func WritePage(f *os.File, id shared.PageID, data []byte) error {
	if len(data) != shared.PageSize {
		return fmt.Errorf("write page %d: invalid page size %d", id, shared.PageSize)
	}

	if _, err := f.WriteAt(data, PageOffset(id)); err != nil {
		return fmt.Errorf("write page %d: %w", id, err)
	}

	return nil
}
