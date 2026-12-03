package cli

import (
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

	file, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	if n, err := file.WriteString(t); err != nil {
		return fmt.Errorf("write relation to %q: wrote %d of %d bytes: %w",
			path, n, len(t), err)
	}

	if err = ReadPage(file, 0); err != nil {
		return err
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
