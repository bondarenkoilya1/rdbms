package relation

import (
	"fmt"
	"strings"
)

func Encode(r Relation) ([]byte, error) {
	if len(r.Cols) == 0 {
		return nil, fmt.Errorf("invalid relation data")
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("[relation:%s;cells:", r.Name))

	for _, c := range r.Cols {
		fmt.Fprintf(&builder, "{%s:%d}", c.Name, c.DataType)
	}

	builder.WriteString("]\n")
	return []byte(builder.String()), nil
}
