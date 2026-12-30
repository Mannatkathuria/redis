package server

import (
	"io"
	"log"
	"net"
	"strconv"

	"github.com/mannatkathuria/redis/config"
)

func RunTCPServer() {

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

	// Temporary echo handler for testing TCP connectivity.
	// We will replace this with RESP2 parsing later.
	_, err := io.Copy(conn, conn)

	if err != nil {
		log.Printf("connection error: %v", err)
	}

	log.Printf("client disconnected: %s", conn.RemoteAddr())
}
