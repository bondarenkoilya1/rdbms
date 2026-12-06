package storage

import (
	shared "beeDB"
	"encoding/binary"
	"fmt"
	"os"
)

/*
	PageHeader

[0:4] - Page type
[4:8] - Next Page or -1
*/
type PageHeader struct {
	Type     PageType
	NextPage shared.PageID
}

func encodePageHeader(header PageHeader) []byte {
	buffer := make([]byte, PageHeaderSize)
	binary.LittleEndian.PutUint32(buffer[0:4], header.Type)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(header.NextPage))

	return buffer
}

func decodePageHeader(header []byte) (PageHeader, error) {
	if len(header) != PageHeaderSize {
		return PageHeader{}, fmt.Errorf("invalid page header size")
	}

	return PageHeader{
		Type:     PageType(binary.LittleEndian.Uint32(header[0:4])),
		NextPage: shared.PageID(binary.LittleEndian.Uint32(header[4:8])),
	}, nil
}

func getPageType(f *os.File, page shared.PageID) (PageType, error) {
	if f == nil {
		return 0, ErrInvalidFile
	}

	buffer, err := ReadPage(f, page)
	if err != nil {
		return 0, fmt.Errorf("get page type: %w", err)
	}

	header, err := decodePageHeader(buffer[:PageHeaderSize])
	if err != nil {
		return 0, fmt.Errorf("get page type: %w", err)
	}

	return header.Type, nil
}

// todo: refactor ReadPage to get the buffer at params and write there

// we don't read each page fully, create func with ReadAt and for 4 bytes
// add var to mark offset of page header els
func SetNextPage(f *os.File, page shared.PageID, newNext shared.PageID) error {
	if f == nil {
		return ErrInvalidFile
	}

	if page == newNext {
		return fmt.Errorf("page cannot reference itself")
	}

	currentPageType, err := getPageType(f, page)
	if err != nil {
		return fmt.Errorf("get current page type: %w", err)
	}

	if newNext != InvalidPageNumber {
		nextPageType, err := getPageType(f, newNext)
		if err != nil {
			return fmt.Errorf("get next page type: %w", err)
		}

		if currentPageType != nextPageType {
			return fmt.Errorf("pages with different types cannot be linked")
		}
	}

	var buffer [4]byte
	binary.LittleEndian.PutUint32(buffer[:], uint32(newNext))

	if _, err := f.WriteAt(buffer[:], PageOffset(page)+4); err != nil {
		return fmt.Errorf("write new next page number: %w", err)
	}

	return nil
}
