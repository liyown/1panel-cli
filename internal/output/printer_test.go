package output

import (
	"bytes"
	"strings"
	"testing"
)

type item struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func TestFormats(t *testing.T) {
	for _, f := range []string{"json", "yaml", "name", "table"} {
		var b bytes.Buffer
		if e := (Printer{Format: f, Out: &b}).Print([]item{{Name: "x", Status: "ok"}}); e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(b.String(), "x") {
			t.Fatalf("%s: %s", f, b.String())
		}
	}
}
