package storage

import (
	shared "beeDB"
	"encoding/binary"
	"fmt"
	"os"
)

/*
  [0:8]    Magic bytes
  [8:12]   Page size
  [12:16]  Page count
  [16:20]  System catalog root page
  [20:512] Reserved
*/

func WriteHeader(f *os.File) error {
	if f == nil {
		return fmt.Errorf("invalid file")
	}

	appName := os.Getenv("APP_NAME")
	if appName == "" {
		return fmt.Errorf("APP_NAME variable is not specified inside .env file")
	}

	buffer := make([]byte, 512)
	copy(buffer[0:8], appName)
	binary.LittleEndian.PutUint32(buffer[8:12], shared.PageSize)
	binary.LittleEndian.PutUint32(buffer[12:16], 1)
	binary.LittleEndian.PutUint32(buffer[16:20], 0)

	_, err := f.WriteAt(buffer, 0)
	if err != nil {
		return fmt.Errorf("write header: %w", err)
	}
}
