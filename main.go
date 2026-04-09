package main

import (
	"log"
	"mock-iso/spec"
	"net"
	"os"
	"sync/atomic"
	"time"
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

	// Atomic config pointer
	var configPtr atomic.Value
	configPtr.Store(cfg)

	// Start reloader every minute
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			newCfg, err := LoadConfig(configFile)
			if err != nil {
				log.Printf("Failed to reload config: %v, keeping old config", err)
				continue
			}
			configPtr.Store(newCfg)
			log.Println("Configuration reloaded successfully")
		}
	}()

	// Helper to get current config
	getConfig := func() *Config {
		return configPtr.Load().(*Config)
	}

	spec, err := spec.GetSpecByPath(getConfig().specPath)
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
		go handleConnection(conn, getConfig, spec)
	}
}
