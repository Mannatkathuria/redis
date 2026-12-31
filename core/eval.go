package core

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func syncEvalPING(args []string, c net.Conn) error {

	var b []byte

	if len(args) > 1 {
		return errors.New("Expected 1 argument for PING")
	}

	if len(args) == 0 {
		b = Encode("PONG", true)
	} else {
		b = Encode(args[0], false)
	}

	_, err := c.Write(b)

	return err
}

// func asyncEvalPING(args []string, w io.Writer) error {

// 	var b []byte

// 	if len(args) > 1 {
// 		return errors.New("expected 1 argument for PING")
// 	}

// 	if len(args) == 0 {
// 		b = Encode("PONG", true)
// 	} else {
// 		b = Encode(args[0], false)
// 	}

// 	_, err := w.Write(b)

// 	return err
// }

func SyncEvalAndRespond(cmd *RedisCmd, c net.Conn) error {

	switch cmd.Cmd {
	case "PING":
		return syncEvalPING(cmd.Args, c)
	default:
		return syncEvalPING(cmd.Args, c)
	}
}

func evalPING(args []string, w io.Writer) error {

	if len(args) > 1 {
		return errors.New("wrong number of arguments for PING")
	}

	if len(args) == 0 {
		_, err := io.WriteString(w, "+PONG\r\n")
		return err
	}

	_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n",
		len(args[0]), args[0])

	return err
}

func evalSET(args []string, w io.Writer) error {

	if len(args) != 2 && len(args) != 4 {
		return errors.New("wrong number of arguments for SET")
	}

	key := args[0]
	value := args[1]

	var expiry time.Duration

	if len(args) == 4 {

		if !strings.EqualFold(args[2], "EX") {
			return errors.New("unsupported SET option")
		}

		seconds, err := strconv.ParseInt(args[3], 10, 64)

		if err != nil || seconds <= 0 {
			return errors.New("invalid expire time in SET")
		}

		if seconds > int64((1<<63-1)/int64(time.Second)) {
			return errors.New("expire time is too large")
		}

		expiry = time.Duration(seconds) * time.Second
	}

	DB.Set(key, value, expiry)

	_, err := io.WriteString(w, "+OK\r\n")

	return err
}

func evalGET(args []string, w io.Writer) error {

	if len(args) != 1 {
		return errors.New("wrong number of arguments for GET")
	}

	value, exists := DB.Get(args[0])

	if !exists {
		_, err := io.WriteString(w, "$-1\r\n")
		return err
	}

	_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n",
		len(value), value)

	return err
}

func evalTTL(args []string, w io.Writer) error {

	if len(args) != 1 {
		return errors.New("wrong number of arguments for TTL")
	}

	ttl := DB.TTL(args[0])

	_, err := fmt.Fprintf(w, ":%d\r\n", ttl)

	return err
}

func evalDEL(args []string, w io.Writer) error {

	if len(args) == 0 {
		return errors.New("wrong number of arguments for DEL")
	}

	deleted := DB.Del(args...)

	_, err := fmt.Fprintf(w, ":%d\r\n", deleted)

	return err
}

func EvalAndRespond(cmd *RedisCmd, w io.Writer) error {

	switch strings.ToUpper(cmd.Cmd) {

	case "PING":
		return evalPING(cmd.Args, w)

	case "SET":
		return evalSET(cmd.Args, w)

	case "GET":
		return evalGET(cmd.Args, w)

	case "TTL":
		return evalTTL(cmd.Args, w)

	case "DEL":
		return evalDEL(cmd.Args, w)

	default:
		return errors.New("unknown command")
	}
}

// Keep this name because your current epoll server calls it.
func AsyncEvalAndRespond(cmd *RedisCmd, w io.Writer) error {
	return EvalAndRespond(cmd, w)
}

// func AsyncEvalAndRespond(cmd *RedisCmd, w io.Writer) error {
// 	switch cmd.Cmd {
// 	case "PING":
// 		return asyncEvalPING(cmd.Args, w)
// 	default:
// 		return asyncEvalPING(cmd.Args, w)
// 	}
// }
