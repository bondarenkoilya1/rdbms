package storage

import (
	shared "beeDB"
	"fmt"
	"os"
)

func PageOffset(id shared.PageID) int64 {
	return shared.HeaderSize + shared.PageSize*int64(id)
}

func ReadPage(f *os.File, id shared.PageID, b []byte) error {
	if len(b) != shared.PageSize {
		return fmt.Errorf("invalid page buffer size: %d", len(b))
	}

	_, err := f.ReadAt(b, PageOffset(id))
	return err
}

func ReadPageHeader(f *os.File, id shared.PageID, b []byte) error {
	if f == nil {
		return ErrInvalidFile
	}

	if len(b) != PageHeaderSize {
		return fmt.Errorf("wrong buffer size")
	}

	if _, err := f.ReadAt(b, PageOffset(id)); err != nil {
		return fmt.Errorf("read page header %d: %w", id, err)
	}

	return nil
}

// WritePage accepts data maximum of PageSize-PageHeaderSize bytes
func WritePage(f *os.File, id shared.PageID, header PageHeader, data []byte) error {
	if f == nil {
		return ErrInvalidFile
	}

	if len(data) != shared.PageSize-PageHeaderSize {
		return fmt.Errorf("write page %d: invalid payload size %d", id, shared.PageSize)
	}

	buffer := make([]byte, shared.PageSize)

	copy(buffer, encodePageHeader(header))
	copy(buffer[PageHeaderSize:], data)

	if _, err := f.WriteAt(buffer, PageOffset(id)); err != nil {
		return fmt.Errorf("write page %d: %w", id, err)
	}

	return nil
}
