// Package control carries bounded JSON messages over Elçi's local user socket.
package control

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const MaxMessageBytes = 64 * 1024

var errMessageTooLarge = errors.New("control message exceeds 64 KiB")

type wire struct {
	reader *bufio.Reader
	writer io.Writer
}

func newWire(conn io.ReadWriter) wire {
	return wire{reader: bufio.NewReaderSize(conn, MaxMessageBytes+1), writer: conn}
}

// The caller supplies a pointer to the concrete message type expected at this step.
func (wire wire) read(value interface{}) error {
	line, err := wire.reader.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) || len(line) > MaxMessageBytes+1 {
		return errMessageTooLarge
	}
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) != 0 {
			return io.ErrUnexpectedEOF
		}
		return err
	}
	line = bytes.TrimSpace(line)
	if len(line) == 0 || line[0] != '{' {
		return errors.New("control message must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("decode control message: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errors.New("control frame must contain one JSON object")
	}
	return nil
}

// Requests, replies, and approval messages share one writer and size bound.
func (wire wire) write(value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) > MaxMessageBytes {
		return errMessageTooLarge
	}
	n, err := wire.writer.Write(append(data, '\n'))
	if err == nil && n != len(data)+1 {
		return io.ErrShortWrite
	}
	return err
}
