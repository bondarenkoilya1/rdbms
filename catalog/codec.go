package catalog

import (
	"beeDB/relation"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var relationRegExp = regexp.MustCompile(`^\[relation:([^;]+);cells:(.*?)]$`)

// encode() probably will just range all received relations and relation.Encode them

func decode(s string) (relation.Relation, error) {
	matches := relationRegExp.FindStringSubmatch(s)
	if len(matches) == 0 {
		return relation.Relation{}, fmt.Errorf("relation was not found")
	}

	if strings.ContainsAny(matches[1], "{}:;[]") {
		return relation.Relation{}, fmt.Errorf("invalid relation name: %q", matches[1])
	}

	cols := strings.SplitAfter(matches[2], "}")
	if cols[len(cols)-1] == "" {
		cols = cols[:len(cols)-1]
	}

	if len(cols) == 0 {
		return relation.Relation{}, fmt.Errorf("relation has no columns")
	}

	rel := relation.Relation{
		Name: matches[1],
		Cols: make([]relation.Column, 0, len(cols)),
	}

	for _, c := range cols {
		mid := strings.LastIndex(c, ":")
		if !strings.HasPrefix(c, "{") ||
			!strings.HasSuffix(c, "}") ||
			mid <= 1 ||
			mid >= len(c)-2 {
			return relation.Relation{}, fmt.Errorf("invalid column: %q", c)
		}

		cName := c[1:mid]
		if strings.ContainsAny(cName, "{}:;[]") {
			return relation.Relation{}, fmt.Errorf("invalid column name: %q", cName)
		}

		cDataType, err := strconv.Atoi(c[mid+1 : len(c)-1])
		if err != nil {
			return relation.Relation{}, fmt.Errorf("convert data type to int: %w", err)
		}

		if cDataType < int(relation.TypeInteger) || cDataType > int(relation.TypeBool) {
			return relation.Relation{}, fmt.Errorf("invalid data type: %d", cDataType)
		}

		rel.Cols = append(rel.Cols, relation.Column{
			Name:     cName,
			DataType: relation.DataType(cDataType),
		})
	}

	return rel, nil
}
