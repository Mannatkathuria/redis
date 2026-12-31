package server

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/mannatkathuria/redis/config"
	"github.com/mannatkathuria/redis/core"
)

func readCommand(c net.Conn) (*core.RedisCmd, error) {

	buf := make([]byte, 512)

	n, err := c.Read(buf)
	if err != nil {
		return nil, err
	}

	tokens, err := core.DecodeArrayString(buf[:n])
	if err != nil {
		return nil, err
	}

	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	return &core.RedisCmd{
		Cmd:  strings.ToUpper(tokens[0]),
		Args: tokens[1:],
	}, nil
}

func respondError(err error, c net.Conn) {
	_, writeErr := fmt.Fprintf(c, "-ERR %s\r\n", err.Error())
	if writeErr != nil {
		log.Printf("failed to write error response: %v", writeErr)
	}
}

func respond(cmd *core.RedisCmd, c net.Conn) {

	err := core.SyncEvalAndRespond(cmd, c)

	if err != nil {
		respondError(err, c)
	}
}

func RunSyncTCPServer() {

	address := net.JoinHostPort(
		config.Host,
		strconv.Itoa(config.Port),
	)

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to start TCP server: %v", err)
	}

	defer listener.Close()

	log.Printf("TCP server listening on %s", address)

	for {

		conn, err := listener.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		log.Printf("new client connected: %s", conn.RemoteAddr())

		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {

	defer conn.Close()

	log.Printf("handling client: %s", conn.RemoteAddr())

	for {

		cmd, err := readCommand(conn)

		if err != nil {
			log.Printf("client %s disconnected or sent invalid data: %v",
				conn.RemoteAddr(), err)
			return
		}

		log.Printf("received command: %s", cmd.Cmd)

		respond(cmd, conn)
	}
}
