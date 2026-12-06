package relation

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
