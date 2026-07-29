package cmd

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNodeListJSON(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/core/nodes/list" {
			t.Errorf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"code":200,"data":[{"id":1,"name":"local","status":"online"}]}`))
	}))
	defer s.Close()
	root.SetArgs([]string{"--server", s.URL, "--api-key", "secret", "node", "list", "-o", "json"})
	var out, er bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&er)
	if e := root.Execute(); e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(out.Bytes(), []byte(`"name": "local"`)) {
		t.Fatalf("stdout=%s stderr=%s", out.String(), er.String())
	}
	root.SetArgs(nil)
}

func TestMVPCommands(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/websites/search":
			w.Write([]byte(`{"code":200,"data":{"total":1,"items":[{"id":1,"primaryDomain":"example.com","status":"Running"}]}}`))
		case "/api/v2/containers/search":
			w.Write([]byte(`{"code":200,"data":{"total":1,"items":[{"containerID":"abc","name":"nginx","state":"running"}]}}`))
		case "/api/v2/containers/search/log":
			w.Header().Set("Content-Type", "text/event-stream")
			w.(http.Flusher).Flush()
			w.Write([]byte("data: line-one\n\ndata: line-two\n\n"))
		case "/api/v2/logs/tasks/search":
			w.Write([]byte(`{"code":200,"data":{"total":1,"items":[{"id":"task-1","name":"install","status":"Success"}]}}`))
		case "/api/v2/test":
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), `"x":1`) {
				t.Errorf("body=%s", b)
			}
			w.Write([]byte(`{"ok":true}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	run := func(args ...string) string {
		t.Helper()
		base := []string{"--server", s.URL, "--api-key", "secret"}
		root.SetArgs(append(base, args...))
		var out, er bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&er)
		if e := root.Execute(); e != nil {
			t.Fatalf("args=%v err=%v stderr=%s", args, e, er.String())
		}
		return out.String()
	}
	if x := run("website", "list", "-o", "json"); !strings.Contains(x, "example.com") {
		t.Fatal(x)
	}
	if x := run("container", "logs", "nginx", "--tail", "2"); x != "line-one\nline-two\n" {
		t.Fatalf("logs=%q", x)
	}
	_ = run("task", "wait", "task-1", "--interval", "1ms", "--timeout", "1s")
	if x := run("api", "post", "/api/v2/test", "--data", `{"x":1}`, "--raw"); !strings.Contains(x, "ok") {
		t.Fatal(x)
	}
}
