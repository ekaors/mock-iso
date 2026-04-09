package main

import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"time"

	"github.com/moov-io/iso8583"
)

func handleConnection(conn net.Conn, getConfig func() *Config, spec *iso8583.MessageSpec) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Printf("error closing connection: %v", err)
		}
	}(conn)
	msg, _ := getMessage(conn, spec)

	//err := iso8583.Describe(msg, os.Stdout)
	//if err != nil {
	//	log.Printf("failed to describe: %v", err)
	//	return
	//}

	if msg == nil {
		log.Printf("failed to get MTI")
		return
	}

	mti, err := msg.GetMTI()
	if err != nil {
		log.Printf("failed to get MTI: %v", err)
		return
	}

	cfg := getConfig()
	mtiCfg, ok := cfg.MTIs[mti]
	if !ok {
		log.Printf("no config for MTI %s, ignoring", mti)
		return
	}

	// wait before answering
	if mtiCfg.TimeBeforeAnswer > 0 {
		time.Sleep(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
	}

	// create response message
	resp, err := msg.Clone()
	if err != nil {
		log.Printf("failed to clone message: %v", err)
	}
	// set response MTI (replace last two digits "00" with "10")
	respMTI := getResponseMTI(mti)
	resp.MTI(respMTI)

	// apply overrides from config
	for fieldNum, overrides := range mtiCfg.FieldOverrides {

		err := resp.MarshalPath(fieldNum, overrides)
		if err != nil {
			log.Printf("failed to set subfield %s for field %d: %v", fieldNum, fieldNum, err)

		}
	}
	//composite := resp.GetField(55).(*field.Composite)
	//composite.MarshalPath("0x5f24", "123456")
	sendPacked(resp, conn)
	//iso8583.Describe(resp, log.Writer())
	log.Printf("handled MTI %s -> %s, overrides: %v", mti, respMTI, mtiCfg.FieldOverrides)
}

// getResponseMTI returns the MTI for the response.
// If the last two digits of the request MTI are "00", they are replaced with "10".
// Otherwise, the original MTI is returned.
func getResponseMTI(mti string) string {
	if len(mti) == 4 && mti[2:] == "00" {
		return mti[:2] + "10"
	}
	return mti
}

func getMessage(conn net.Conn, spec *iso8583.MessageSpec) (*iso8583.Message, error) {
	for {
		// read message length (2 bytes, big-endian)
		lenBuf := make([]byte, 2)
		if _, err := io.ReadFull(conn, lenBuf); err != nil {
			if err != io.EOF {
				log.Printf("error reading length: %v", err)
			}
			return nil, err
		}
		length := binary.BigEndian.Uint16(lenBuf)

		// read message data
		data := make([]byte, length)
		if _, err := io.ReadFull(conn, data); err != nil {
			log.Printf("error reading message: %v", err)
			return nil, err
		}

		//bytes.NewReader(data).WriteTo(os.Stdout)

		// unpack ISO8583 message
		msg := iso8583.NewMessage(spec)
		if err := msg.Unpack(data); err != nil {
			log.Printf("unpack error: %v", err)
			return nil, err
		}
		return msg, nil
	}
}

func sendPacked(resp *iso8583.Message, conn net.Conn) {
	// pack and send response
	packed, err := resp.Pack()
	if err != nil {
		log.Printf("failed to pack response: %v", err)
		return
	}
	if err := binary.Write(conn, binary.BigEndian, uint16(len(packed))); err != nil {
		log.Printf("failed to write response length: %v", err)
		return
	}
	if _, err := conn.Write(packed); err != nil {
		log.Printf("failed to write response: %v", err)
		return
	}
}
