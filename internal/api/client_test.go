package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestToken(t *testing.T) {
	if got := Token("secret", "1700000000"); got != "198a204df3db26ddc8cb0c5d03f1a05f" {
		t.Fatalf("token=%s", got)
	}
}
func TestOperateNode(t *testing.T) {
	s := httptest.NewServer(httpHandler(func(path string) {
		if !strings.Contains(path, "operateNode=n1") {
			t.Errorf("path=%s", path)
		}
	}))
	defer s.Close()
	c := New(ClientConfig{BaseURL: s.URL, APIKey: "k"})
	if _, e := c.DoRaw(context.Background(), RequestOptions{Method: "GET", Path: "/x", OperateNode: "n1"}); e != nil {
		t.Fatal(e)
	}
}
func TestBusinessError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"code":500,"message":"node offline"}`)) }))
	defer s.Close()
	c := New(ClientConfig{BaseURL: s.URL, APIKey: "k"})
	var v any
	e := c.DoJSON(context.Background(), RequestOptions{Method: "GET", Path: "/x"}, &v)
	if e == nil {
		t.Fatal("expected business error")
	}
}
func TestTimeout(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(100 * time.Millisecond) }))
	defer s.Close()
	c := New(ClientConfig{BaseURL: s.URL, APIKey: "k", Timeout: 10 * time.Millisecond})
	if _, e := c.DoRaw(context.Background(), RequestOptions{Method: "GET", Path: "/x"}); e == nil {
		t.Fatal("expected timeout")
	}
}
func TestTLSVerification(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) }))
	defer s.Close()
	c := New(ClientConfig{BaseURL: s.URL, APIKey: "k"})
	if _, e := c.DoRaw(context.Background(), RequestOptions{Method: "GET", Path: "/x"}); e == nil {
		t.Fatal("expected TLS error")
	}
	c = New(ClientConfig{BaseURL: s.URL, APIKey: "k", InsecureTLS: true})
	if _, e := c.DoRaw(context.Background(), RequestOptions{Method: "GET", Path: "/x"}); e != nil {
		t.Fatal(e)
	}
}
func TestStream(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f := w.(http.Flusher)
		w.Write([]byte("one"))
		f.Flush()
		w.Write([]byte("two"))
	}))
	defer s.Close()
	c := New(ClientConfig{BaseURL: s.URL, APIKey: "k", Timeout: time.Millisecond})
	var b strings.Builder
	if e := c.Stream(context.Background(), RequestOptions{Method: "GET", Path: "/x"}, &b); e != nil {
		t.Fatal(e)
	}
	if b.String() != "onetwo" {
		t.Fatal(b.String())
	}
}

type httpHandler func(string)

func (h httpHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h(r.URL.RequestURI())
	w.WriteHeader(200)
	w.Write([]byte(`{}`))
}
