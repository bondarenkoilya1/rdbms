package catalog

import (
	shared "beeDB"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
	"os"
	"regexp"
)

//func CreateCatalogPage(f *os.File, data []byte) error {
//}

// ReadRelations receives the relations from system catalog file.
// ReadRelations would probably error If it gets any other files except catalog ones,
// because encoding syntax is different
func ReadRelations(f *os.File, pages []shared.PageID) ([]relation.Relation, error) {
	signatures, err := readSignatures(f, pages)
	if err != nil {
		return nil, fmt.Errorf("read signatures: %w", err)
	}

	relations := make([]relation.Relation, 0, len(signatures))
	for _, s := range signatures {
		r, err := decode(s)
		if err != nil {
			return nil, fmt.Errorf("decode relation: %w", err)
		}

		relations = append(relations, r)
	}

	return relations, nil
}

func readSignatures(f *os.File, pages []shared.PageID) ([]string, error) {
	if f == nil {
		return nil, shared.ErrInvalidFile
	}

	if len(pages) == 0 {
		return nil, nil
	}

	buffer := make([]byte, storage.PageSize*len(pages))
	for i, p := range pages {
		start := i * storage.PageSize
		end := start + storage.PageSize

		if err := storage.ReadPage(f, p, buffer[start:end]); err != nil {
			return nil, fmt.Errorf("read page %d: %w", p, err)
		}
	}

	r := regexp.MustCompile(`\[relation:.+?;cells:.+?]`)
	signatures := r.FindAllString(string(buffer), -1)

	return signatures, nil
}
