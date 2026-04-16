package main

import (
	"fmt"
	"log"
	"mock-iso/spec"
	"net"
	//_ "net/http/pprof"
	"os"
	"sync/atomic"
	"time"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: server <port> <config.yaml>")
	}
	configFile := os.Args[2]
	port := os.Args[1]
	cfg, err := LoadConfig(configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	f, err := os.OpenFile("mock.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}
	defer f.Close()

	log.SetOutput(f)

	// Atomic config pointer
	var configPtr atomic.Value
	configPtr.Store(cfg)
	var reqs atomic.Uint32
	reqs.Store(0)

	//go http.ListenAndServe(":6060", nil)

	// Start reloader every minute
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			newCfg, err := LoadConfig(configFile)
			if err != nil {
				log.Printf("Failed to reload config: %v, keeping old config", err)
				continue
			}
			configPtr.Store(newCfg)
			fmt.Printf("Requests last minute: %v\n", reqs.Load())
			reqs.Store(0)
			//log.Println("Configuration reloaded successfully")
		}
	}()

	// Helper to get current config
	getConfig := func() *Config {
		return configPtr.Load().(*Config)
	}

	spec, err := spec.GetSpecByPath(getConfig().specPath)
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()
	log.Printf("Server listening on :%s\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		log.Printf("Accepted Connection: %v -> %v\n", conn.RemoteAddr(), conn.LocalAddr())
		go handle(conn, getConfig, spec, &reqs)
	}
}
