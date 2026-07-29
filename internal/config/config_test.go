package config

import "testing"
import (
	"os"
	"strings"
	"time"
)

func TestSaveLoad(t *testing.T) {
	p := t.TempDir() + "/config.yaml"
	f := File{Current: "local", Contexts: map[string]Context{"local": {Server: "https://x", Credential: "local"}}}
	if e := f.Save(p); e != nil {
		t.Fatal(e)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0600 {
		t.Fatalf("mode=%04o", st.Mode().Perm())
	}
	g, e := Load(p)
	if e != nil {
		t.Fatal(e)
	}
	c, e := g.Resolve("")
	if e != nil || c.Server != "https://x" {
		t.Fatalf("%+v %v", c, e)
	}
}
func TestDurationEncoding(t *testing.T) {
	p := t.TempDir() + "/c"
	f := File{Contexts: map[string]Context{"x": {Server: "x", Timeout: Duration(30 * time.Second)}}}
	if e := f.Save(p); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "timeout: 30s") {
		t.Fatalf("%s", b)
	}
}
