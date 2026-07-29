package service

import (
	"bytes"
	"strings"
	"testing"
)

func TestDecodeSSE(t *testing.T) {
	var b bytes.Buffer
	if e := DecodeSSE(strings.NewReader("event: log\ndata: one\n\ndata: two\n\n"), &b); e != nil {
		t.Fatal(e)
	}
	if b.String() != "one\ntwo\n" {
		t.Fatalf("%q", b.String())
	}
}
func TestDecodeSSEError(t *testing.T) {
	var b bytes.Buffer
	e := DecodeSSE(strings.NewReader("event: error\ndata: disconnected\n\n"), &b)
	if e == nil || !strings.Contains(e.Error(), "disconnected") {
		t.Fatal(e)
	}
}
