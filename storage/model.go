package storage

import (
	shared "beeDB"
	"errors"
	"math"
)

var (
	ErrInvalidFile = errors.New("invalid file")
)

type PageType = uint32

const (
	PageHeaderSize                  = 8
	InvalidPageNumber shared.PageID = math.MaxUint32
)
const (
	PageData = iota
	PageCatalog
)
