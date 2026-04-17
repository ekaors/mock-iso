package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/moov-io/iso8583"
)

var (
	reStepNow        = regexp.MustCompile(`\{\{__now:([^}]*)\}\}`)
	reStepRandDigits = regexp.MustCompile(`\{\{__randDigits:(\d+)\}\}`)
	reStepRandHex    = regexp.MustCompile(`\{\{__randHex:(\d+)\}\}`)
)

type job struct {
	data []byte
	time time.Time
}

func handle(conn net.Conn, getConfig func() *Config, spec *iso8583.MessageSpec, a *atomic.Uint32) {
	defer func(conn net.Conn) {
		log.Printf("closing connection: %v", conn.RemoteAddr())
		err := conn.Close()
		if err != nil {
			log.Printf("error closing connection: %v", err)
		}
	}(conn)
	jobCh := make(chan job, 1000)
	go func() {
		for msg := range jobCh {
			resp, _ := processMessage(msg.data, msg.time, spec, getConfig)
			if resp == nil {
				continue
			}
			sendPacked(resp, conn, false)
		}
	}()
	for {
		bytes, err := getMessageBytes(conn)
		if err != nil {
			return
		}
		a.Add(1)
		jobCh <- job{bytes, time.Now()}
	}
}

func handleConnection(conn net.Conn, getConfig func() *Config, spec *iso8583.MessageSpec) error {
	msg, err := getMessage(conn, spec)
	if err != nil {
		return err
	}

	if msg == nil {
		log.Printf("msg is null")
		return nil
	}
	ntime := time.Now()

	mti, err := msg.GetMTI()
	if err != nil {
		log.Printf("failed to get MTI: %v", err)
		return nil
	}

	cfg := getConfig()
	mtiCfg, ok := cfg.MTIs[mti]
	if !ok {
		log.Printf("no config for MTI %s, ignoring", mti)
		return nil
	}

	// wait before answering
	if mtiCfg.TimeBeforeAnswer > 0 {
		ntime = ntime.Add(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
		//time.Sleep(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
	}

	// create response message
	//resp, err := msg.Clone()
	resp := iso8583.NewMessage(spec)

	// copy only the fields listed in returned-fields
	for _, path := range mtiCfg.ReturnedFields {
		var val string
		err := msg.UnmarshalPath(path, &val)
		err = resp.MarshalPath(path, val)
		//log.Printf("field %s should be %s.", path, val)
		if err != nil {
			log.Printf("failed to get field %s from request: %v", path, err)
			continue
		}
	}

	// set response MTI (replace last two digits "00" with "10")
	respMTI := getResponseMTI(mti)
	resp.MTI(respMTI)

	// apply overrides from config
	for fieldNum, overrides := range mtiCfg.FieldOverrides {
		overrides, _ = expandStepPlaceholders(overrides)
		//log.Printf("Replaced placeholders to %s", overrides)
		err := resp.MarshalPath(fieldNum, overrides)
		if err != nil {
			log.Printf("failed to set subfield %s for field %d: %v", fieldNum, fieldNum, err)

		}
	}

	if mtiCfg.TimeBeforeAnswer > 0 {
		//ntime.Add(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
		time.Sleep(ntime.Sub(time.Now()))
		//log.Printf("Send at:%s now: %s delta: %s", ntime, time.Now(), ntime.Sub(time.Now()))
	}
	sendPacked(resp, conn, false)
	//iso8583.Describe(resp, log.Writer())
	log.Printf("handled MTI %s -> %s, overrides: %v", mti, respMTI, mtiCfg.FieldOverrides)

	return nil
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
	data, err := getMessageBytes(conn)
	if err != nil {
		return nil, err
	}

	msg := iso8583.NewMessage(spec)

	// unpack ISO8583 message
	if err := msg.Unpack(data); err != nil {
		log.Printf("unpack error: %v", err)
		return nil, err
	}
	return msg, nil
}

func getMessageBytes(conn net.Conn) ([]byte, error) {
	lenBuf := make([]byte, 4)
	// read message length
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		log.Printf("error reading length: %v", err)
		return nil, err
	}
	ls := strings.TrimSpace(string(lenBuf))
	log.Printf("reading length: %v", ls)
	parsed, err := strconv.Atoi(ls)
	if err != nil {
		log.Printf("tcp read 4ascii: invalid length %q: %w", ls, err)
		return nil, err
	}
	length := parsed

	// read message data
	data := make([]byte, length)
	if _, err := io.ReadFull(conn, data); err != nil {
		log.Printf("error reading message: %v", err)
		return nil, err
	}
	return data, nil
}

func sendPacked(resp *iso8583.Message, conn net.Conn, debug bool) {
	// pack and send response
	packed, err := resp.Pack()
	if err != nil {
		log.Printf("failed to pack response: %v", err)
		return
	}

	lenBuf := []byte(fmt.Sprintf("%04d", len(packed)))
	log.Printf("Sending response to %v: %v bytes", conn.RemoteAddr(), len(packed))
	if _, err := conn.Write(lenBuf); err != nil {
		log.Printf("failed to write response: %v", err)
		return
	}
	if debug {
		log.Printf(hex.Dump(packed))
	}

	if _, err := conn.Write(packed); err != nil {
		log.Printf("failed to write response: %v", err)
		return
	}
}

func processMessage(data []byte, ntime time.Time, spec *iso8583.MessageSpec, getConfig func() *Config) (*iso8583.Message, error) {
	msg := iso8583.NewMessage(spec)
	if err := msg.Unpack(data); err != nil {
		log.Printf("unpack error: %v", err)
		return nil, err
	}

	mti, err := msg.GetMTI()
	if err != nil {
		log.Printf("failed to get MTI: %v", err)
		return nil, err
	}

	cfg := getConfig()
	mtiCfg, ok := cfg.MTIs[mti]
	if !ok {
		log.Printf("no config for MTI %s, ignoring", mti)
		return nil, err
	}

	// wait before answering
	if mtiCfg.TimeBeforeAnswer > 0 {
		ntime = ntime.Add(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
		//time.Sleep(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
	}

	// create response message
	//resp, err := msg.Clone()
	resp := iso8583.NewMessage(spec)

	// copy only the fields listed in returned-fields
	for _, path := range mtiCfg.ReturnedFields {
		var val string
		err := msg.UnmarshalPath(path, &val)
		err = resp.MarshalPath(path, val)
		//log.Printf("field %s should be %s.", path, val)
		if err != nil {
			log.Printf("failed to get field %s from request: %v", path, err)
			continue
		}
	}

	// set response MTI (replace last two digits "00" with "10")
	respMTI := getResponseMTI(mti)
	resp.MTI(respMTI)

	// apply overrides from config
	for fieldNum, overrides := range mtiCfg.FieldOverrides {
		overrides, _ = expandStepPlaceholders(overrides)
		//log.Printf("Replaced placeholders to %s", overrides)
		err := resp.MarshalPath(fieldNum, overrides)
		if err != nil {
			log.Printf("failed to set subfield %s for field %d: %v", fieldNum, fieldNum, err)

		}
	}

	if mtiCfg.TimeBeforeAnswer > 0 {
		//ntime.Add(time.Duration(mtiCfg.TimeBeforeAnswer) * time.Millisecond)
		time.Sleep(ntime.Sub(time.Now()))
		//log.Printf("Send at:%s now: %s delta: %s", ntime, time.Now(), ntime.Sub(time.Now()))
	}

	return resp, nil
}

func expandStepPlaceholders(s string) (string, error) {
	var err error
	for reStepNow.MatchString(s) {
		loc := reStepNow.FindStringSubmatchIndex(s)
		if loc == nil || len(loc) < 4 {
			break
		}
		layout := strings.TrimSpace(s[loc[2]:loc[3]])
		if layout == "" {
			layout = "0102150405"
		}
		repl := time.Now().In(time.Local).Format(layout)
		s = s[:loc[0]] + repl + s[loc[1]:]
	}
	s, err = expandRandDigits(s)
	if err != nil {
		return "", err
	}
	s, err = expandRandHex(s)
	if err != nil {
		return "", err
	}
	return s, nil
}

func expandRandDigits(s string) (string, error) {
	for {
		loc := reStepRandDigits.FindStringSubmatchIndex(s)
		if loc == nil || len(loc) < 4 {
			return s, nil
		}
		n, err := strconv.Atoi(s[loc[2]:loc[3]])
		if err != nil || n < 1 || n > 256 {
			return "", fmt.Errorf("__randDigits: invalid length %q", s[loc[2]:loc[3]])
		}
		buf := make([]byte, n)
		for i := range buf {
			v, err := rand.Int(rand.Reader, big.NewInt(10))
			if err != nil {
				return "", fmt.Errorf("__randDigits: %w", err)
			}
			buf[i] = byte('0' + v.Int64())
		}
		s = s[:loc[0]] + string(buf) + s[loc[1]:]
	}
}

func expandRandHex(s string) (string, error) {
	const digits = "0123456789abcdef"
	for {
		loc := reStepRandHex.FindStringSubmatchIndex(s)
		if loc == nil || len(loc) < 4 {
			return s, nil
		}
		n, err := strconv.Atoi(s[loc[2]:loc[3]])
		if err != nil || n < 1 || n > 512 {
			return "", fmt.Errorf("__randHex: invalid length %q", s[loc[2]:loc[3]])
		}
		var b strings.Builder
		b.Grow(n)
		for i := 0; i < n; i++ {
			v, err := rand.Int(rand.Reader, big.NewInt(16))
			if err != nil {
				return "", fmt.Errorf("__randHex: %w", err)
			}
			b.WriteByte(digits[v.Int64()])
		}
		s = s[:loc[0]] + b.String() + s[loc[1]:]
	}
}
