package relation

import (
	shared "beeDB"
	"beeDB/storage"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var relationRegExp = regexp.MustCompile(`^\[relation:([^;]+);cells:(.*?)]$`)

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

func ReadRelation(f *os.File, pages []shared.PageID) (Relation, error) {
	s, err := readRelationsSignature(f, pages)
	if err != nil {
		return Relation{}, fmt.Errorf("decode: %w", err)
	}

	return decode(s)
}

func decode(s string) (Relation, error) {
	matches := relationRegExp.FindStringSubmatch(s)
	if len(matches) == 0 {
		return Relation{}, fmt.Errorf("relation was not found")
	}
	if strings.ContainsAny(matches[1], "{}:;[]") {
		return Relation{}, fmt.Errorf("invalid relation name: %q", matches[1])
	}

	cols := strings.SplitAfter(matches[2], "}")
	if cols[len(cols)-1] == "" {
		cols = cols[:len(cols)-1]
	}
	if len(cols) == 0 {
		return Relation{}, fmt.Errorf("relation has no columns")
	}
	relation := Relation{
		Name: matches[1],
		Cols: make([]Column, 0, len(cols)),
	}

	for _, c := range cols {
		mid := strings.LastIndex(c, ":")

		if !strings.HasPrefix(c, "{") ||
			!strings.HasSuffix(c, "}") ||
			mid <= 1 ||
			mid >= len(c)-2 {
			return Relation{}, fmt.Errorf("invalid column: %q", c)
		}

		cName := c[1:mid]
		if strings.ContainsAny(cName, "{}:;[]") {
			return Relation{}, fmt.Errorf("invalid column name: %q", cName)
		}
		cDataType, err := strconv.Atoi(c[mid+1 : len(c)-1])
		if err != nil {
			return Relation{}, fmt.Errorf("convert data type to int: %w", err)
		}
		if cDataType < int(TypeInteger) || cDataType > int(TypeBool) {
			return Relation{}, fmt.Errorf("invalid data type: %d", cDataType)
		}

		relation.Cols = append(relation.Cols, Column{
			Name:     cName,
			DataType: DataType(cDataType),
		})
	}

	return relation, nil
}

func readRelationsSignature(f *os.File, pages []shared.PageID) (string, error) {
	if f == nil {
		return "", shared.ErrInvalidFile
	}

	if len(pages) == 0 {
		return "", fmt.Errorf("invalid pages data")
	}

	buffer := make([]byte, 0, shared.PageSize*len(pages))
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
