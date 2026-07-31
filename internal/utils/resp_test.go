package utils

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestToRESPSingleArg(t *testing.T) {
	result := ToRESP("hello")
	expected := "+hello\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPMultipleArgs(t *testing.T) {
	result := ToRESP("SET", "key", "value")
	expected := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPEmptyArg(t *testing.T) {
	result := ToRESP("")
	expected := "+\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPError(t *testing.T) {
	result := ToRESPError("ERR something went wrong")
	expected := "-ERR something went wrong\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestParseRESPValid(t *testing.T) {
	input := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n"
	result, err := ParseRESP(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 args, got %d", len(result))
	}
	if result[0] != "SET" || result[1] != "key" || result[2] != "value" {
		t.Errorf("unexpected args: %v", result)
	}
}

func TestParseRESPInvalidHeader(t *testing.T) {
	_, err := ParseRESP("not a resp string")
	if err == nil {
		t.Fatal("expected error for invalid header")
	}
}

func TestParseRESPInvalidCount(t *testing.T) {
	_, err := ParseRESP("*abc\r\n")
	if err == nil {
		t.Fatal("expected error for invalid count")
	}
}

func TestParseRESPEmptyInput(t *testing.T) {
	_, err := ParseRESP("")
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestEncodeRESPString(t *testing.T) {
	result, err := EncodeRESP("hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "$5\r\nhello\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPStringSlice(t *testing.T) {
	result, err := EncodeRESP([]string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "*3\r\n$1\r\na\r\n$1\r\nb\r\n$1\r\nc\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPInt(t *testing.T) {
	result, err := EncodeRESP(42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := ":42\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPInt64(t *testing.T) {
	result, err := EncodeRESP(int64(100))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := ":100\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPErr(t *testing.T) {
	result, err := EncodeRESP(errors.New("test error"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "-test error\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPNil(t *testing.T) {
	result, err := EncodeRESP(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "$-1\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPAnySlice(t *testing.T) {
	result, err := EncodeRESP([]any{"hello", 42, nil})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Contains(result, []byte("$5\r\nhello\r\n")) {
		t.Error("expected to contain hello")
	}
	if !bytes.Contains(result, []byte(":42\r\n")) {
		t.Error("expected to contain 42")
	}
	if !bytes.Contains(result, []byte("$-1\r\n")) {
		t.Error("expected to contain nil")
	}
}

func TestEncodeRESPUnsupportedType(t *testing.T) {
	_, err := EncodeRESP(3.14)
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
}

func TestMustEncodeRESP(t *testing.T) {
	result := MustEncodeRESP("hello")
	expected := "$5\r\nhello\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestMustEncodeRESPNil(t *testing.T) {
	result := MustEncodeRESP(nil)
	expected := "$-1\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPCompat(t *testing.T) {
	result := EncodeRESPCompat("test")
	expected := "$4\r\ntest\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPArray(t *testing.T) {
	result := ToRESPArray([]string{"GET", "key"})
	expected := "*2\r\n$3\r\nGET\r\n$3\r\nkey\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPArrayEmpty(t *testing.T) {
	result := ToRESPArray([]string{})
	expected := "*0\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestParseREPSingleElement(t *testing.T) {
	input := "*1\r\n$4\r\nPING\r\n"
	result, err := ParseRESP(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 || result[0] != "PING" {
		t.Errorf("expected [PING], got %v", result)
	}
}

func TestParseRESPMissingBulkString(t *testing.T) {
	input := "*1\r\nNOTBULK\r\n"
	_, err := ParseRESP(input)
	if err == nil {
		t.Fatal("expected error for missing bulk string prefix")
	}
}

func TestEncodeRESPNestedAnySlice(t *testing.T) {
	inner := []any{"a", "b"}
	result, err := EncodeRESP([]any{inner, "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Contains(result, []byte("*2\r\n")) {
		t.Error("expected nested array")
	}
	if !bytes.Contains(result, []byte("$1\r\nc\r\n")) {
		t.Error("expected c element")
	}
}

func TestEncodeREPSpecialChars(t *testing.T) {
	result, err := EncodeRESP("hello world\nwith\nnewlines")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Contains(result, []byte("hello world\nwith\nnewlines")) {
		t.Error("expected special chars preserved")
	}
}

func TestEncodeRESPEmptyString(t *testing.T) {
	result, err := EncodeRESP("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "$0\r\n\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPEmptySlice(t *testing.T) {
	result, err := EncodeRESP([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "*0\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestEncodeRESPNegativeInt(t *testing.T) {
	result, err := EncodeRESP(-1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := ":-1\r\n"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, string(result))
	}
}

func TestToRESPManyArgs(t *testing.T) {
	args := make([]string, 100)
	for i := range args {
		args[i] = "arg"
	}
	result := ToRESP(args...)
	if !strings.HasPrefix(string(result), "*100\r\n") {
		t.Error("expected 100 element array")
	}
}

func TestParseRESPReadStringError(t *testing.T) {
	// Truncated data: *1\r\n$3\r\n (dollar line says 3 but no data follows)
	data := []byte("*1\r\n$3\r\n")
	_, err := ParseRESP(string(data))
	if err == nil {
		t.Error("expected error for truncated data")
	}
}

func TestParseRESPInvalidBulkLen(t *testing.T) {
	// *1\r\n$abc\r\n (non-numeric bulk length)
	data := []byte("*1\r\n$abc\r\n")
	_, err := ParseRESP(string(data))
	if err == nil {
		t.Error("expected error for invalid bulk length")
	}
}

func TestParseRESPTruncatedBulkString(t *testing.T) {
	// *1\r\n$10\r\nshort (length says 10 but only 5 bytes)
	data := []byte("*1\r\n$10\r\nshort")
	_, err := ParseRESP(string(data))
	if err == nil {
		t.Error("expected error for truncated bulk string")
	}
}

func TestEncodeRESPUnsupportedTypeFloat(t *testing.T) {
	_, err := EncodeRESP(3.14)
	if err == nil {
		t.Error("expected error for unsupported float type")
	}
}

func TestEncodeRESPNestedArrayError(t *testing.T) {
	// Array containing an unsupported type
	_, err := EncodeRESP([]any{3.14})
	if err == nil {
		t.Error("expected error for nested unsupported type")
	}
}

func TestParseRESPBulkStringLineNoNewline(t *testing.T) {
	// *1\r\n$3 (dollar + length but no \n, then EOF)
	data := []byte("*1\r\n$3")
	_, err := ParseRESP(string(data))
	if err == nil {
		t.Error("expected error when bulk length line has no newline")
	}
}
