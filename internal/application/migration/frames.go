package migration

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
)

const (
	frameManifest   byte = 'M'
	frameSection    byte = 'S'
	frameRow        byte = 'R'
	frameHeaderLen       = 5
	maxFramePayload      = 64 << 20
)

// writeFrame writes one length-prefixed record into the encrypted stream.
func writeFrame(w io.Writer, kind byte, payload []byte) error {
	if len(payload) > maxFramePayload {
		return ErrInvalidInput
	}
	var header [frameHeaderLen]byte
	binary.BigEndian.PutUint32(header[:4], uint32(len(payload)))
	header[4] = kind
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	_, err := w.Write(payload)
	return err
}

// readFrame reads one bounded record; EOF is only returned before a header.
func readFrame(r *bufio.Reader) (byte, []byte, error) {
	var header [frameHeaderLen]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return 0, nil, io.EOF
		}
		return 0, nil, ErrInvalidPackage
	}
	length := binary.BigEndian.Uint32(header[:4])
	if length > maxFramePayload {
		return 0, nil, ErrInvalidPackage
	}
	payload := make([]byte, int(length))
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, ErrInvalidPackage
		}
	}
	return header[4], payload, nil
}
