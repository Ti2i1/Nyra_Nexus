// Package wire defines the versioned protocol on a private pair of inherited pipes.
package wire

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

const Version = 1
const maxFrame = 2 * 1024 * 1024 // bounded larger candidate exports

type Request struct {
	Version int             `json:"version"`
	ID      uint64          `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Response struct {
	Version int             `json:"version"`
	ID      uint64          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   string          `json:"error,omitempty"`
}

type Reader struct{ input *bufio.Scanner }

func NewReader(r io.Reader) *Reader {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), maxFrame)
	return &Reader{input: scanner}
}

func (r *Reader) Read(value any) error {
	if !r.input.Scan() {
		if err := r.input.Err(); err != nil {
			return err
		}
		return io.EOF
	}
	return Decode(r.input.Bytes(), value)
}

func Decode(input []byte, value any) error {
	if !utf8.Valid(input) {
		return errors.New("invalid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return errors.New("unexpected data after JSON value")
	}
	return nil
}

func Write(w io.Writer, value any) error {
	frame, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(frame)+1 >= maxFrame {
		return errors.New("IPC message exceeds frame limit")
	}
	size, err := w.Write(append(frame, '\n'))
	if err == nil && size != len(frame)+1 {
		return io.ErrShortWrite
	}
	return err
}
