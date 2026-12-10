package pgoclean

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

const (
	sampleTypeField   = 1
	mappingField      = 3
	timeNanosField    = 9
	trimmedSourceFile = "github.com/SuzerainY/stone-chess-go/internal/eval/eval.go"
	functionName      = "github.com/SuzerainY/stone-chess-go/internal/eval.Evaluate"
)

func key(number, wire uint64) []byte {
	return binary.AppendUvarint(nil, number<<wireTypeBits|wire)
}

func bytesField(number uint64, payload string) []byte {
	out := key(number, wireBytes)
	out = binary.AppendUvarint(out, uint64(len(payload)))
	return append(out, payload...)
}

func varintField(number, v uint64) []byte {
	return binary.AppendUvarint(key(number, wireVarint), v)
}

func fixedField(number, wire uint64, size int) []byte {
	return append(key(number, wire), make([]byte, size)...)
}

func stringTableOf(entries ...string) []byte {
	var out []byte
	for _, s := range entries {
		out = append(out, bytesField(stringTable, s)...)
	}
	return out
}

func zipped(t *testing.T, raw []byte) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf
}

func cleaned(t *testing.T, raw []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := Clean(zipped(t, raw), &out); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&out)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestCleanKeepsOnlyTheLastElementOfAbsolutePaths(t *testing.T) {
	tests := []struct{ in, want string }{
		{`C:\Users\someone\AppData\Local\Temp\go-build1\b001\bench.test.exe`, "bench.test.exe"},
		{`c:/Users/someone/stone/bench.test.exe`, "bench.test.exe"},
		{"/home/someone/go-build1/b001/bench.test", "bench.test"},
		{"/Users/someone/bench.test", "bench.test"},
		{`\\server\share\bench.test.exe`, "bench.test.exe"},
		{`C:\Users\someone\bench.test.exe2026-12-10 00:47:22 -0600 CST`, "bench.test.exe2026-12-10 00:47:22 -0600 CST"},
		{`C:\WINDOWS\SYSTEM32\ntdll.dll`, "ntdll.dll"},
		{trimmedSourceFile, trimmedSourceFile},
		{"runtime/proc.go", "runtime/proc.go"},
		{functionName, functionName},
		{"nanoseconds", "nanoseconds"},
		{"C:", "C:"},
		{"1:/x", "1:/x"},
		{"", ""},
	}
	for _, tt := range tests {
		if got, want := cleaned(t, stringTableOf(tt.in)), stringTableOf(tt.want); !bytes.Equal(got, want) {
			t.Errorf("%q cleaned to %q, want %q", tt.in, got, want)
		}
	}
}

func TestCleanCopiesEveryOtherFieldUnchanged(t *testing.T) {
	var raw []byte
	for _, f := range [][]byte{
		bytesField(sampleTypeField, string(varintField(1, 2))),
		bytesField(mappingField, `C:\Users\someone\bench.test.exe`),
		stringTableOf("", "cpu", "nanoseconds"),
		varintField(timeNanosField, 1<<62),
		fixedField(timeNanosField, wireFixed64, fixed64Size),
		fixedField(timeNanosField, wireFixed32, fixed32Size),
	} {
		raw = append(raw, f...)
	}
	if got := cleaned(t, raw); !bytes.Equal(got, raw) {
		t.Fatalf("cleaned to %x, want the input %x", got, raw)
	}
}

func TestCleanRejectsMalformedProfiles(t *testing.T) {
	stringKey := key(stringTable, wireBytes)
	tests := map[string][]byte{
		"a truncated key":                 {0x80},
		"a truncated varint":              append(key(1, wireVarint), 0x80),
		"a string longer than the rest":   append(stringKey, 5, 'a'),
		"a string length past 2^63":       binary.AppendUvarint(stringKey, 1<<63),
		"a truncated fixed64":             append(key(1, wireFixed64), 1, 2, 3),
		"a truncated fixed32":             append(key(1, wireFixed32), 1),
		"a group, which proto3 never has": key(1, 3),
		"an unknown wire type":            key(1, 7),
	}
	for name, raw := range tests {
		if err := Clean(zipped(t, raw), io.Discard); err == nil {
			t.Errorf("%s: Clean succeeded, want an error", name)
		}
	}
}

func TestCleanRejectsInputThatIsNotGzipped(t *testing.T) {
	if err := Clean(bytes.NewReader(stringTableOf("nanoseconds", "cpu")), io.Discard); !errors.Is(err, gzip.ErrHeader) {
		t.Fatalf("Clean = %v, want %v", err, gzip.ErrHeader)
	}
}

func FuzzCleaningTwiceChangesNothing(f *testing.F) {
	f.Add(stringTableOf(`C:\Users\someone\bench.test.exe`, "cpu"))
	f.Add(append(varintField(timeNanosField, 7), bytesField(mappingField, "/home/x")...))
	f.Fuzz(func(t *testing.T, raw []byte) {
		once, err := cleanMessage(raw)
		if err != nil {
			return
		}
		twice, err := cleanMessage(once)
		if err != nil || !bytes.Equal(once, twice) {
			t.Fatalf("cleaning %x gave %x, then %x, %v", raw, once, twice, err)
		}
	})
}
