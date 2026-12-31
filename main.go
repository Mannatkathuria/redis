package main

import (
	"flag"
	"github.com/mannatkathuria/redis/config"
	"github.com/mannatkathuria/redis/server"
	"log"
)

func main() {
	flag.StringVar(&config.Host, "host", "127.0.0.1", "IPv4 address to bind")
	flag.IntVar(&config.Port, "port", 7379, "TCP port")
	flag.Int64Var(&config.MaxMemory, "maxmemory", 64*1024*1024, "approximate data memory limit in bytes")
	flag.Parse()
	if config.Port < 1 || config.Port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}
	if config.MaxMemory <= 0 {
		log.Fatal("maxmemory must be positive")
	}
	log.Printf("starting server on %s:%d (maxmemory=%d, eviction=LRU)", config.Host, config.Port, config.MaxMemory)
	if err := server.RunAsyncTCPServer(); err != nil {
		log.Fatal(err)
	}
}
