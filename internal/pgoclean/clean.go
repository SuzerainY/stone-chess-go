package pgoclean

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	wireVarint     = 0
	wireFixed64    = 1
	wireBytes      = 2
	wireFixed32    = 5
	wireTypeBits   = 3
	wireTypeMask   = 1<<wireTypeBits - 1
	fixed64Size    = 8
	fixed32Size    = 4
	stringTable    = 6
	stringTableKey = stringTable<<wireTypeBits | wireBytes
	separators     = `/\`
)

var (
	errTruncated = errors.New("truncated field")
	errWireType  = errors.New("unsupported wire type")
)

type field struct {
	key   uint64
	value []byte
}

func Clean(r io.Reader, w io.Writer) error {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("read profile: %w", err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return fmt.Errorf("read profile: %w", err)
	}
	cleaned, err := cleanMessage(raw)
	if err != nil {
		return fmt.Errorf("parse profile: %w", err)
	}
	zw := gzip.NewWriter(w)
	if _, err := zw.Write(cleaned); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	return nil
}

func cleanMessage(raw []byte) ([]byte, error) {
	out := make([]byte, 0, len(raw))
	for len(raw) > 0 {
		f, rest, err := readField(raw)
		if err != nil {
			return nil, err
		}
		out = appendField(out, f)
		raw = rest
	}
	return out, nil
}

func readField(raw []byte) (field, []byte, error) {
	key, n := binary.Uvarint(raw)
	if n <= 0 {
		return field{}, nil, fmt.Errorf("key at %d bytes from the end: %w", len(raw), errTruncated)
	}
	body := raw[n:]
	prefix, size, err := valueSize(key&wireTypeMask, body)
	if err != nil {
		return field{}, nil, fmt.Errorf("field %d: %w", key>>wireTypeBits, err)
	}
	return field{key: key, value: body[prefix : prefix+size]}, body[prefix+size:], nil
}

func valueSize(wire uint64, body []byte) (int, int, error) {
	switch wire {
	case wireVarint:
		_, n := binary.Uvarint(body)
		return fitting(0, n, body)
	case wireFixed64:
		return fitting(0, fixed64Size, body)
	case wireFixed32:
		return fitting(0, fixed32Size, body)
	case wireBytes:
		size, n := binary.Uvarint(body)
		if n <= 0 || size > uint64(len(body)-n) {
			return 0, 0, errTruncated
		}
		return n, int(size), nil
	}
	return 0, 0, fmt.Errorf("%d: %w", wire, errWireType)
}

func fitting(prefix, size int, body []byte) (int, int, error) {
	if size <= 0 || size > len(body) {
		return 0, 0, errTruncated
	}
	return prefix, size, nil
}

func appendField(out []byte, f field) []byte {
	out = binary.AppendUvarint(out, f.key)
	if f.key&wireTypeMask != wireBytes {
		return append(out, f.value...)
	}
	value := f.value
	if f.key == stringTableKey {
		value = withoutDirectory(value)
	}
	out = binary.AppendUvarint(out, uint64(len(value)))
	return append(out, value...)
}

func withoutDirectory(s []byte) []byte {
	if !isAbsolute(s) {
		return s
	}
	return s[bytes.LastIndexAny(s, separators)+1:]
}

func isAbsolute(s []byte) bool {
	if len(s) > 0 && strings.IndexByte(separators, s[0]) >= 0 {
		return true
	}
	return len(s) > 2 && isLetter(s[0]) && s[1] == ':' && strings.IndexByte(separators, s[2]) >= 0
}

func isLetter(c byte) bool {
	return 'a' <= c|' ' && c|' ' <= 'z'
}
