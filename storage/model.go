package storage

import "errors"

var (
	ErrInvalidFile = errors.New("invalid file")
)

type PageType = uint32

const PageHeaderSize = 4
const (
	PageData = iota
	PageCatalog
)
