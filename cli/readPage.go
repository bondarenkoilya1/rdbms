package cli

import (
	shared "beeDB"
	"io"
	"os"
)

func ReadPage(f *os.File, pageID shared.PageID) ([]byte, error) {
	offset := int64(pageID) * shared.PageSize
	buffer := make([]byte, shared.PageSize)

	if _, err := f.ReadAt(buffer, offset); err != nil && err != io.EOF {
		return nil, err
	}

	return buffer, nil
}
