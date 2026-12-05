package relation

import (
	shared "beeDB"
	"beeDB/storage"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func Encode(r Relation) ([]byte, error) {
	if len(r.Cols) == 0 {
		return nil, fmt.Errorf("invalid relation data")
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("[relation:%s;cells:", r.Name))

	for _, c := range r.Cols {
		fmt.Fprintf(
			&builder,
			"{%s:%d}",
			c.Name, c.DataType,
		)
	}

	builder.WriteString("]\n")

	return []byte(builder.String()), nil
}

// Decode should return ready Relation datatype, not just string \ todo

func readRelationsSignature(f *os.File, pages []shared.PageID) (string, error) {
	if f == nil {
		return "", shared.ErrInvalidFile
	}

	if len(pages) == 0 {
		return "", fmt.Errorf("invalid pages data")
	}

	buffer := make([]byte, shared.PageSize*len(pages))
	for _, p := range pages {
		content, err := storage.ReadPage(f, p)
		if err != nil {
			return "", fmt.Errorf("read page %d: %w", p, err)
		}

		buffer = append(buffer, content...)
	}

	r := regexp.MustCompile(`\[relation:.+?;cells:.+?]`)
	relation := r.Find(buffer)
	if len(relation) == 0 {
		return "", ErrRelationNotFound
	}

	return string(relation), nil
}
