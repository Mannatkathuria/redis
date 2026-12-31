package main

import (
	"flag"
	"log"

	"github.com/mannatkathuria/redis/config"
	"github.com/mannatkathuria/redis/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "host", "0.0.0.0", "host for server")
	flag.IntVar(&config.Port, "port", 7379, "port for server")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Println("server is running")
	// server.RunSyncTCPServer()
	server.RunAsyncTCPServer()
}
