package catalog

import (
	shared "beeDB"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
	"os"
	"regexp"
)

// AddCatalogPage automatically installs the nextPage to InvalidPageNumber
// because we suggest that you almost always may not know its value
func AddCatalogPage(f *os.File, page shared.PageID, b []byte) error {
	const root shared.PageID = 0
	const payloadSize = storage.PageSize - storage.PageHeaderSize
	if b == nil {
		b = make([]byte, payloadSize)
	} else if len(b) != payloadSize {
		return fmt.Errorf("invalid catalog page buffer size: got %d, want %d", len(b), payloadSize)
	}

	var last shared.PageID
	if page != root {
		var err error
		last, err = storage.FindLastPageInChain(f, root)
		if err != nil {
			return fmt.Errorf("find catalog tail: %w", err)
		}
	}

	header := storage.PageHeader{
		Type:     storage.PageCatalog,
		NextPage: storage.InvalidPageNumber,
	}
	if err := storage.WritePage(f, page, header, b); err != nil {
		return fmt.Errorf("write catalog page %d: %w", page, err)
	}

	if page != root {
		if err := storage.SetNextPage(f, last, page); err != nil {
			return fmt.Errorf("link catalog page %d to %d: %w", last, page, err)
		}
	}

	return nil
}

// ListRelations receives the relations from system catalog file.
// ListRelations would probably error If it gets any other files except catalog ones,
// because encoding syntax is different
func ListRelations(f *os.File, pages []shared.PageID) ([]relation.Relation, error) {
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
