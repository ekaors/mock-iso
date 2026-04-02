package main

import (
	"log"
	"mock-iso/spec"
	"net"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: server <config.yaml>")
	}
	configFile := os.Args[1]
	cfg, err := LoadConfig(configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	spec := spec.TestSpec
	listener, err := net.Listen("tcp", ":8181")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()
	log.Println("Server listening on :8181")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go handleConnection(conn, cfg, spec)
	}
}
