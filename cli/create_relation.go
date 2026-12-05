package cli

import (
	shared "beeDB"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
	"os"
)

func HandleCreateRelation(path string, r relation.Relation) error {
	encoded, err := relation.Encode(r)
	if err != nil {
		return fmt.Errorf("create relation template: %w", err)
	}

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	_, _ = relation.Decode(file, []shared.PageID{1, 2, 3})

	pageCount, err := storage.GetPageCount(file)
	if err != nil {
		return fmt.Errorf("create relation: %w", err)
	}

	// calculate required pages, allocates
	required := (len(encoded) + shared.PageSize - 1) / shared.PageSize
	data := make([]byte, required*shared.PageSize)
	copy(data, encoded)

	// calculate offset and write pages
	offset := int64(shared.HeaderSize) +
		int64(pageCount)*int64(shared.PageSize)
	if _, err := file.WriteAt(data, offset); err != nil {
		return fmt.Errorf("write relation: %w", err)
	}

	if err := storage.UpdatePageCount(file, pageCount+uint32(required)); err != nil {
		return fmt.Errorf("create relation: %w", err)
	}
	return nil
}
