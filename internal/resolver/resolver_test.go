package resolver

import (
	"strings"
	"testing"
)

type item struct{ ID, Name string }

func TestResolve(t *testing.T) {
	x := []item{{"abc", "web"}, {"def", "web"}}
	v, e := Resolve("abc", x, func(x item) string { return x.ID }, func(x item) string { return x.Name })
	if e != nil || v.ID != "abc" {
		t.Fatal(v, e)
	}
	if _, e = Resolve("web", x, func(x item) string { return x.ID }, func(x item) string { return x.Name }); e == nil || !strings.Contains(e.Error(), "ambiguous") {
		t.Fatal(e)
	}
}
