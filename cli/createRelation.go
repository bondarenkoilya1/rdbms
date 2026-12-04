package cli

import (
	shared "beeDB"
	"beeDB/storage"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
)

type DataType uint8

const (
	TypeInteger DataType = iota
	TypeText
	TypeBool
)

type Column struct {
	Name     string
	DataType DataType
}

type Relation struct {
	Name string
	Cols []Column
}

var (
	ErrInvalidArgumentCount = errors.New("invalid argument count")
)

func HandleCreateRelation(path string, r Relation) error {
	t, err := createRelationTemplate(r)
	if err != nil {
		return fmt.Errorf("create relation template: %w", err)
	}

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	pageCount, err := storage.GetPageCount(file)
	if err != nil {
		return fmt.Errorf("create relation: %w", err)
	}

	// calculate required pages, allocate
	required := (len(t) + shared.PageSize - 1) / shared.PageSize
	data := make([]byte, required*shared.PageSize)
	copy(data, t)

	// calculate offset and write pages
	offset := int64(shared.HeaderSize) +
		int64(pageCount)*int64(shared.PageSize)

	if _, err := file.WriteAt(data, offset); err != nil {
		return fmt.Errorf("write relation: %w", err)
	}

	// update page count
	buffer := make([]byte, 4)
	binary.LittleEndian.PutUint32(buffer, pageCount+uint32(required))
	if _, err := file.WriteAt(buffer, 12); err != nil {
		return fmt.Errorf("write page count: %w", err)
	}

	return nil
}

func createRelationTemplate(r Relation) (string, error) {
	var template strings.Builder
	template.WriteString(fmt.Sprintf("[relation:%s;cells:", r.Name))

	if len(r.Cols) == 0 {
		return "", fmt.Errorf("create relation: %w", ErrInvalidArgumentCount)
	}

	for _, c := range r.Cols {
		template.WriteString(fmt.Sprintf("{%s:%d}", c.Name, c.DataType))
	}
	template.WriteString("]\n")
	return template.String(), nil
}
