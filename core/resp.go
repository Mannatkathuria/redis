package core

import (
	"errors"
	"fmt"
	"strconv"
)

func findCRLF(b []byte, start int) (int, error) {
	for i := start; i+1 < len(b); i++ {
		if b[i] == '\r' && b[i+1] == '\n' {
			return i, nil
		}
	}
	return 0, ErrNeedMoreData
}
func readSimpleString(b []byte) (string, int, error) {
	end, e := findCRLF(b, 1)
	if e != nil {
		return "", 0, e
	}
	return string(b[1:end]), end + 2, nil
}
func readError(b []byte) (string, int, error) { return readSimpleString(b) }
func readInt64(b []byte) (int64, int, error) {
	end, e := findCRLF(b, 1)
	if e != nil {
		return 0, 0, e
	}
	n, e := strconv.ParseInt(string(b[1:end]), 10, 64)
	if e != nil {
		return 0, 0, fmt.Errorf("invalid RESP integer: %w", e)
	}
	return n, end + 2, nil
}
func readBulkString(b []byte) (interface{}, int, error) {
	end, e := findCRLF(b, 1)
	if e != nil {
		return nil, 0, e
	}
	n, e := strconv.ParseInt(string(b[1:end]), 10, 64)
	if e != nil || n < -1 {
		return nil, 0, errors.New("invalid RESP bulk length")
	}
	pos := end + 2
	if n == -1 {
		return nil, pos, nil
	}
	if n > int64(len(b)-pos-2) {
		return nil, 0, ErrNeedMoreData
	}
	sz := int(n)
	if b[pos+sz] != '\r' || b[pos+sz+1] != '\n' {
		return nil, 0, errors.New("invalid bulk string terminator")
	}
	return string(b[pos : pos+sz]), pos + sz + 2, nil
}
func readArr(b []byte) (interface{}, int, error) {
	end, e := findCRLF(b, 1)
	if e != nil {
		return nil, 0, e
	}
	n, e := strconv.ParseInt(string(b[1:end]), 10, 64)
	if e != nil || n < -1 || n > 1_000_000 {
		return nil, 0, errors.New("invalid RESP array length")
	}
	pos := end + 2
	if n == -1 {
		return nil, pos, nil
	}
	a := make([]interface{}, int(n))
	for i := range a {
		v, used, e := DecodeOne(b[pos:])
		if e != nil {
			return nil, 0, e
		}
		a[i] = v
		pos += used
	}
	return a, pos, nil
}
func DecodeOne(b []byte) (interface{}, int, error) {
	if len(b) == 0 {
		return nil, 0, ErrNeedMoreData
	}
	switch b[0] {
	case '+':
		return readSimpleString(b)
	case '-':
		return readError(b)
	case ':':
		return readInt64(b)
	case '$':
		return readBulkString(b)
	case '*':
		return readArr(b)
	default:
		return nil, 0, errors.New("unknown RESP data type")
	}
}
func Decode(b []byte) (interface{}, error) { v, _, e := DecodeOne(b); return v, e }
func DecodeArrayString(b []byte) ([]string, error) {
	v, n, e := DecodeOne(b)
	if e != nil {
		return nil, e
	}
	if n != len(b) {
		return nil, errors.New("trailing RESP data")
	}
	a, ok := v.([]interface{})
	if !ok {
		return nil, errors.New("expected RESP array")
	}
	out := make([]string, len(a))
	for i, x := range a {
		s, ok := x.(string)
		if !ok {
			return nil, fmt.Errorf("array element %d is not a bulk string", i)
		}
		out[i] = s
	}
	return out, nil
}
func Encode(v interface{}, simple bool) []byte {
	switch x := v.(type) {
	case string:
		if simple {
			return []byte(fmt.Sprintf("+%s\r\n", x))
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(x), x))
	case int:
		return []byte(fmt.Sprintf(":%d\r\n", x))
	case int64:
		return []byte(fmt.Sprintf(":%d\r\n", x))
	}
	return nil
}
