package prompt

import (
	"bytes"
	"strings"
	"testing"
)

func TestConfirm(t *testing.T) {
	var out bytes.Buffer
	ok, e := Confirm(strings.NewReader("y\n"), &out, "danger", true, false)
	if e != nil || !ok {
		t.Fatal(ok, e)
	}
	if _, e = Confirm(strings.NewReader(""), &out, "danger", false, false); e == nil {
		t.Fatal("expected non-tty error")
	}
}
