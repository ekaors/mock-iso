package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/network"
	"io"
	"log"
	"mock-iso/spec"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatalf("Usage: %s <server:port> <msg_file> <spec_file>", os.Args[0])
	}
	serverAddr := os.Args[1]
	jsonFile := os.Args[2]
	specFile := os.Args[3]
	lenType := "4be" //or 4ascii
	if len(os.Args) == 5 {
		lenType = os.Args[4]
	}

	// Read and parse XML
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		log.Fatalf("Failed to read JSON file: %v", err)
	}

	// Create ISO8583 message with the spec used by the server
	spec, err := spec.GetSpecByPath(specFile)
	//spec := spec.TestSpec
	//exp, _ := specs.Builder.ExportJSON(spec)
	//os.WriteFile("spec.json2", exp, 0666)
	//exp, _ = os.ReadFile("spec.json2")
	//spec, err = specs.Builder.ImportJSON(exp)

	if err != nil {
		log.Fatalf("Failed to pack message: %v", err)
	}

	msg := iso8583.NewMessage(spec)
	err = msg.UnmarshalJSON(data)
	if err != nil {
		log.Fatalf("Failed to pack message: %v", err)
	}

	// Connect to server
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	send(conn, msg, lenType)
	send(conn, msg, lenType)
	send(conn, msg, lenType)
	respMsg := iso8583.NewMessage(spec)
	receive(conn, respMsg, lenType)
	receive(conn, respMsg, lenType)
	receive(conn, respMsg, lenType)
}

func send(conn net.Conn, msg *iso8583.Message, lenType string) {
	// Pack message
	packed, err := msg.Pack()
	if err != nil {
		log.Fatalf("Failed to pack message: %v", err)
	}

	// Send length prefix + packed message
	lenBuf := make([]byte, 2)
	switch lenType {
	case "2be":
		lenBuf = make([]byte, 2)
		binary.BigEndian.PutUint16(lenBuf, uint16(len(packed)))
	case "4be":
		lenBuf = make([]byte, 4)
		binary.BigEndian.PutUint32(lenBuf, uint32(len(packed)))
	case "4ascii":
		lenBuf = []byte(fmt.Sprintf("%04d", len(packed)))
	case "BCD":
		var buf bytes.Buffer
		header := network.NewBCD2BytesHeader()
		header.SetLength(len(packed))
		header.WriteTo(&buf)
		lenBuf = buf.Bytes()
	default:
		log.Fatalf("Failed to set length: %v", err)
	}

	if _, err := conn.Write(lenBuf); err != nil {
		log.Fatalf("Failed to send length: %v", err)
	}
	if _, err := conn.Write(packed); err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
	//log.Printf("Sent: %v \n %v", lenBuf, packed)
	log.Printf(hex.Dump(lenBuf))
	log.Printf(hex.Dump(packed))
	log.Printf("Sent %d bytes", len(packed))

}

func receive(conn net.Conn, respMsg *iso8583.Message, lenType string) {
	// Read response length
	respLenBytes := 4
	if lenType == "2be" || lenType == "BCD" {
		respLenBytes = 2
	}
	respLenBuf := make([]byte, respLenBytes)
	if _, err := io.ReadFull(conn, respLenBuf); err != nil {
		log.Fatalf("Failed to read response length: %v", err)
	}
	var respData []byte
	switch lenType {
	case "2be":
		respLen := binary.BigEndian.Uint16(respLenBuf)
		respData = make([]byte, respLen)
	case "4be":
		respLen := binary.BigEndian.Uint32(respLenBuf)
		respData = make([]byte, respLen)
	case "4ascii":
		ls := strings.TrimSpace(string(respLenBuf))
		parsed, err := strconv.Atoi(ls)
		if err != nil {
			fmt.Errorf("tcp read 4ascii: invalid length %q: %w", ls, err)
		}
		respData = make([]byte, parsed)
	case "BCD":
		header := network.NewBCD2BytesHeader()
		header.ReadFrom(bytes.NewReader(respLenBuf))
		respData = make([]byte, header.Length())

	default:
		log.Fatalf("Failed to read length")
	}

	// Read response message
	//respData := make([]byte, respLen)
	if _, err := io.ReadFull(conn, respData); err != nil {
		log.Fatalf("Failed to read response message: %v", err)
	}

	log.Printf(hex.Dump(respLenBuf))
	log.Printf(hex.Dump(respData))
	log.Printf("Received %d bytes", len(respData))

	// Unpack response
	if err := respMsg.Unpack(respData); err != nil {
		log.Fatalf("Failed to unpack response: %v", err)
	}

	// Print full message contents (with sensitive data masked)
	//iso8583.Describe(respMsg, os.Stdout)
}
