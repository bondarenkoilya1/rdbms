package storage

import (
	shared "beeDB"
	"encoding/binary"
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

func WritePage(f *os.File, id shared.PageID, pageType PageType, data []byte) error {
	if f == nil {
		return ErrInvalidFile
	}

	if len(data) != shared.PageSize-PageHeaderSize {
		return fmt.Errorf("write page %d: invalid payload size %d", id, shared.PageSize)
	}

	buffer := make([]byte, shared.PageSize)
	header := encodePageHeader(pageType)

	copy(buffer, header)
	copy(buffer[PageHeaderSize:], data)

	if _, err := f.WriteAt(buffer, PageOffset(id)); err != nil {
		return fmt.Errorf("write page %d: %w", id, err)
	}

	return nil
}

/*
[0:4] - Page type
*/

func encodePageHeader(pageType PageType) []byte {
	buffer := make([]byte, PageHeaderSize)
	binary.LittleEndian.PutUint32(buffer, pageType)

	return buffer
}
