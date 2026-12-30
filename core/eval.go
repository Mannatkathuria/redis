package core

import (
	"errors"
	"net"
)

func evalPING(args []string, c net.Conn) error {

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

func EvalAndRespond(cmd *RedisCmd, c net.Conn) error {

	switch cmd.Cmd {
	case "PING":
		return evalPING(cmd.Args, c)
	default:
		return evalPING(cmd.Args, c)
	}
}
