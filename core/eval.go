package core

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func writeBulk(w io.Writer, s string) error {
	_, e := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(s), s)
	return e
}
func evalPING(a []string, w io.Writer) error {
	if len(a) > 1 {
		return errors.New("wrong number of arguments for PING")
	}
	if len(a) == 0 {
		_, e := io.WriteString(w, "+PONG\r\n")
		return e
	}
	return writeBulk(w, a[0])
}
func evalSET(a []string, w io.Writer) error {
	if len(a) != 2 && len(a) != 4 {
		return errors.New("wrong number of arguments for SET")
	}
	var d time.Duration
	if len(a) == 4 {
		if !strings.EqualFold(a[2], "EX") {
			return errors.New("unsupported SET option; use EX seconds")
		}
		n, e := strconv.ParseInt(a[3], 10, 64)
		if e != nil || n <= 0 || n > int64((1<<63-1)/int64(time.Second)) {
			return errors.New("invalid expire time in SET")
		}
		d = time.Duration(n) * time.Second
	}
	if e := DB.Set(a[0], a[1], d); e != nil {
		return e
	}
	_, e := io.WriteString(w, "+OK\r\n")
	return e
}
func evalGET(a []string, w io.Writer) error {
	if len(a) != 1 {
		return errors.New("wrong number of arguments for GET")
	}
	v, ok := DB.Get(a[0])
	if !ok {
		_, e := io.WriteString(w, "$-1\r\n")
		return e
	}
	return writeBulk(w, v)
}
func EvalAndRespond(c *RedisCmd, w io.Writer) error {
	if c == nil {
		return errors.New("nil command")
	}
	a := c.Args
	switch strings.ToUpper(c.Cmd) {
	case "PING":
		return evalPING(a, w)
	case "SET":
		return evalSET(a, w)
	case "GET":
		return evalGET(a, w)
	case "DEL":
		if len(a) == 0 {
			return errors.New("wrong number of arguments for DEL")
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", DB.Del(a...))
		return e
	case "TTL":
		if len(a) != 1 {
			return errors.New("wrong number of arguments for TTL")
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", DB.TTL(a[0]))
		return e
	case "PTTL":
		if len(a) != 1 {
			return errors.New("wrong number of arguments for PTTL")
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", DB.PTTL(a[0]))
		return e
	case "EXPIRE":
		if len(a) != 2 {
			return errors.New("wrong number of arguments for EXPIRE")
		}
		n, e := strconv.ParseInt(a[1], 10, 64)
		if e != nil || n > int64((1<<63-1)/int64(time.Second)) || n < -int64((1<<63-1)/int64(time.Second)) {
			return errors.New("invalid expire time")
		}
		v := 0
		if DB.Expire(a[0], time.Duration(n)*time.Second) {
			v = 1
		}
		_, e = fmt.Fprintf(w, ":%d\r\n", v)
		return e
	case "PERSIST":
		if len(a) != 1 {
			return errors.New("wrong number of arguments for PERSIST")
		}
		v := 0
		if DB.Persist(a[0]) {
			v = 1
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", v)
		return e
	case "EXISTS":
		if len(a) == 0 {
			return errors.New("wrong number of arguments for EXISTS")
		}
		n := 0
		for _, k := range a {
			if DB.Exists(k) {
				n++
			}
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", n)
		return e
	case "INCR", "DECR", "INCRBY":
		var d int64 = 1
		if strings.EqualFold(c.Cmd, "DECR") {
			d = -1
		}
		if strings.EqualFold(c.Cmd, "INCRBY") {
			if len(a) != 2 {
				return errors.New("wrong number of arguments for INCRBY")
			}
			var e error
			d, e = strconv.ParseInt(a[1], 10, 64)
			if e != nil {
				return errors.New("increment is not an integer")
			}
			a = a[:1]
		} else if len(a) != 1 {
			return errors.New("wrong number of arguments")
		}
		v, e := DB.IncrBy(a[0], d)
		if e != nil {
			return errors.New("value is not an integer or out of range")
		}
		_, e = fmt.Fprintf(w, ":%d\r\n", v)
		return e
	case "MGET":
		if len(a) == 0 {
			return errors.New("wrong number of arguments for MGET")
		}
		for _, k := range a {
			v, ok := DB.Get(k)
			if !ok {
				if _, e := io.WriteString(w, "$-1\r\n"); e != nil {
					return e
				}
			} else if e := writeBulk(w, v); e != nil {
				return e
			}
		}
		return nil
	case "MSET":
		if len(a) < 2 || len(a)%2 != 0 {
			return errors.New("wrong number of arguments for MSET")
		}
		for i := 0; i < len(a); i += 2 {
			if e := DB.Set(a[i], a[i+1], 0); e != nil {
				return e
			}
		}
		_, e := io.WriteString(w, "+OK\r\n")
		return e
	case "DBSIZE":
		if len(a) != 0 {
			return errors.New("wrong number of arguments for DBSIZE")
		}
		_, e := fmt.Fprintf(w, ":%d\r\n", DB.Size())
		return e
	case "FLUSHDB":
		if len(a) != 0 {
			return errors.New("wrong number of arguments for FLUSHDB")
		}
		DB.Flush()
		_, e := io.WriteString(w, "+OK\r\n")
		return e
	case "INFO":
		if len(a) > 1 {
			return errors.New("wrong number of arguments for INFO")
		}
		return writeBulk(w, fmt.Sprintf("# Memory\r\nused_memory:%d\r\nmaxmemory:%d\r\ndb_keys:%d\r\n", DB.MemoryUsage(), DB.MaxMemory(), DB.Size()))
	default:
		return errors.New("unknown command")
	}
}
func SyncEvalAndRespond(c *RedisCmd, w io.Writer) error  { return EvalAndRespond(c, w) }
func AsyncEvalAndRespond(c *RedisCmd, w io.Writer) error { return EvalAndRespond(c, w) }
