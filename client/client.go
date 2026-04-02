package main

import (
	"encoding/binary"
	"github.com/moov-io/iso8583"
	"io"
	"log"
	spec2 "mock-iso/spec"
	"net"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatalf("Usage: %s <server:port> <xml_file>", os.Args[0])
	}
	serverAddr := os.Args[1]
	jsonFile := os.Args[2]

	// Read and parse XML
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		log.Fatalf("Failed to read JSON file: %v", err)
	}

	// Create ISO8583 message with the spec used by the server
	spec := spec2.TestSpec
	msg := iso8583.NewMessage(spec)
	err = msg.UnmarshalJSON(data)
	if err != nil {
		log.Fatalf("Failed to pack message: %v", err)
	}

	// Pack message
	packed, err := msg.Pack()
	if err != nil {
		log.Fatalf("Failed to pack message: %v", err)
	}

	// Connect to server
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Send length prefix + packed message
	lenBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBuf, uint16(len(packed)))
	if _, err := conn.Write(lenBuf); err != nil {
		log.Fatalf("Failed to send length: %v", err)
	}
	if _, err := conn.Write(packed); err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
	log.Printf("Sent %d bytes", len(packed))

	// Read response length
	respLenBuf := make([]byte, 2)
	if _, err := io.ReadFull(conn, respLenBuf); err != nil {
		log.Fatalf("Failed to read response length: %v", err)
	}
	respLen := binary.BigEndian.Uint16(respLenBuf)

	// Read response message
	respData := make([]byte, respLen)
	if _, err := io.ReadFull(conn, respData); err != nil {
		log.Fatalf("Failed to read response message: %v", err)
	}

	// Unpack response
	respMsg := iso8583.NewMessage(spec)
	if err := respMsg.Unpack(respData); err != nil {
		log.Fatalf("Failed to unpack response: %v", err)
	}

	// Print full message contents (with sensitive data masked)
	iso8583.Describe(respMsg, os.Stdout)
}
