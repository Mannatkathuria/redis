package core

import (
	"errors"
	"io"
	"net"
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

func asyncEvalPING(args []string, w io.Writer) error {

	var b []byte

	if len(args) > 1 {
		return errors.New("expected 1 argument for PING")
	}

	if len(args) == 0 {
		b = Encode("PONG", true)
	} else {
		b = Encode(args[0], false)
	}

	_, err := w.Write(b)

	return err
}

func SyncEvalAndRespond(cmd *RedisCmd, c net.Conn) error {

	switch cmd.Cmd {
	case "PING":
		return syncEvalPING(cmd.Args, c)
	default:
		return syncEvalPING(cmd.Args, c)
	}
}

func AsyncEvalAndRespond(cmd *RedisCmd, w io.Writer) error {
	switch cmd.Cmd {
	case "PING":
		return asyncEvalPING(cmd.Args, w)
	default:
		return asyncEvalPING(cmd.Args, w)
	}
}
