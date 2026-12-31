package core

import "errors"

var ErrNeedMoreData = errors.New("incomplete RESP message")
