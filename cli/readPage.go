package cli

import (
	shared "beeDB"
	"fmt"
	"os"
)

func ReadPage(f *os.File, pageID shared.PageID) ([]byte, error) {
	offset := shared.HeaderSize + int64(pageID)*shared.PageSize
	buffer := make([]byte, shared.PageSize)

	if _, err := f.ReadAt(buffer, offset); err != nil {
		return nil, fmt.Errorf("read page %d: %w", pageID, err)
	}

	return buffer, nil
}
