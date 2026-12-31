package core

import "errors"

var (
	ErrNeedMoreData = errors.New("incomplete RESP message")
	ErrOutOfMemory  = errors.New("ERR maxmemory limit reached")
)
