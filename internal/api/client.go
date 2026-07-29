package api

import (
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ClientConfig struct {
	BaseURL, APIKey, UserAgent, DefaultNode string
	Timeout                                 time.Duration
	InsecureTLS                             bool
}
type RequestOptions struct {
	Method, Path string
	Query        url.Values
	Body         any
	OperateNode  string
	Headers      http.Header
}
type APIError struct {
	StatusCode                        int
	Code, Message, RequestID, RawBody string
}
type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (e *APIError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("API request failed (%d): %s", e.StatusCode, e.Message)
	}
	return e.Message
}

type Client struct {
	cfg    ClientConfig
	http   *http.Client
	stream *http.Client
}

func New(c ClientConfig) *Client {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: c.InsecureTLS}}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &Client{cfg: c, http: &http.Client{Transport: tr, Timeout: timeout}, stream: &http.Client{Transport: tr}}
}
func Token(key, timestamp string) string {
	h := md5.Sum([]byte("1panel" + key + timestamp))
	return hex.EncodeToString(h[:])
}
func (c *Client) DoJSON(ctx context.Context, o RequestOptions, out any) error {
	b, e := c.do(ctx, o, false)
	if e != nil {
		return e
	}
	if out == nil {
		return nil
	}
	var env envelope
	if json.Unmarshal(b, &env) == nil && env.Code != 0 {
		if env.Code < 200 || env.Code >= 300 {
			return &APIError{StatusCode: env.Code, Code: fmt.Sprint(env.Code), Message: strings.ReplaceAll(env.Message, c.cfg.APIKey, "[REDACTED]"), RawBody: strings.ReplaceAll(string(b), c.cfg.APIKey, "[REDACTED]")}
		}
		if out == nil || len(env.Data) == 0 {
			return nil
		}
		return json.Unmarshal(env.Data, out)
	}
	return json.Unmarshal(b, out)
}
func (c *Client) DoRaw(ctx context.Context, o RequestOptions) ([]byte, error) {
	return c.do(ctx, o, false)
}
func (c *Client) Stream(ctx context.Context, o RequestOptions, w io.Writer) error {
	_, e := c.doStream(ctx, o, w)
	return e
}
func (c *Client) do(ctx context.Context, o RequestOptions, _ bool) ([]byte, error) {
	req, e := c.request(ctx, o)
	if e != nil {
		return nil, e
	}
	r, e := c.http.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	b, readErr := io.ReadAll(r.Body)
	if readErr != nil {
		return nil, fmt.Errorf("read API response: %w", readErr)
	}
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		raw := strings.ReplaceAll(string(b), c.cfg.APIKey, "[REDACTED]")
		return nil, &APIError{StatusCode: r.StatusCode, Message: strings.TrimSpace(raw), RawBody: raw, RequestID: r.Header.Get("X-Request-ID")}
	}
	return b, nil
}
func (c *Client) doStream(ctx context.Context, o RequestOptions, w io.Writer) (int64, error) {
	req, e := c.request(ctx, o)
	if e != nil {
		return 0, e
	}
	r, e := c.stream.Do(req)
	if e != nil {
		return 0, e
	}
	defer r.Body.Close()
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		b, _ := io.ReadAll(r.Body)
		return 0, &APIError{StatusCode: r.StatusCode, Message: strings.TrimSpace(strings.ReplaceAll(string(b), c.cfg.APIKey, "[REDACTED]"))}
	}
	if f, ok := w.(interface{ Flush() error }); ok {
		_ = f.Flush()
	}
	return io.Copy(w, r.Body)
}
func (c *Client) request(ctx context.Context, o RequestOptions) (*http.Request, error) {
	base := strings.TrimRight(c.cfg.BaseURL, "/")
	path := o.Path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(base + path)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for k, v := range o.Query {
		for _, x := range v {
			q.Add(k, x)
		}
	}
	node := o.OperateNode
	if node == "" {
		node = c.cfg.DefaultNode
	}
	if node != "" {
		q.Set("operateNode", node)
	}
	u.RawQuery = q.Encode()
	var body io.Reader
	if o.Body != nil {
		b, e := json.Marshal(o.Body)
		if e != nil {
			return nil, e
		}
		body = strings.NewReader(string(b))
	}
	req, e := http.NewRequestWithContext(ctx, o.Method, u.String(), body)
	if e != nil {
		return nil, e
	}
	ts := fmt.Sprint(time.Now().Unix())
	req.Header.Set("1Panel-Timestamp", ts)
	req.Header.Set("1Panel-Token", Token(c.cfg.APIKey, ts))
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	if o.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range o.Headers {
		if !strings.EqualFold(k, "1Panel-Token") && !strings.EqualFold(k, "1Panel-Timestamp") {
			req.Header[k] = v
		}
	}
	return req, nil
}
