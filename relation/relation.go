package relation

import "errors"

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
	ErrRelationNotFound = errors.New("relation not found")
)
