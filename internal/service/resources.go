package service

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/liyown/1panel-cli/internal/api"
)

type Page[T any] struct {
	Total int64 `json:"total" yaml:"total"`
	Items []T   `json:"items" yaml:"items"`
}
type Website struct {
	ID            uint   `json:"id" yaml:"id"`
	PrimaryDomain string `json:"primaryDomain" yaml:"primaryDomain"`
	Type          string `json:"type" yaml:"type"`
	Status        string `json:"status" yaml:"status"`
	Node          string `json:"node,omitempty" yaml:"node,omitempty"`
}

type Container struct {
	ID      string `json:"containerID" yaml:"containerID"`
	Name    string `json:"name" yaml:"name"`
	Image   string `json:"imageName" yaml:"imageName"`
	State   string `json:"state" yaml:"state"`
	Created string `json:"createTime" yaml:"createTime"`
}
type App struct {
	ID      uint   `json:"id" yaml:"id"`
	Name    string `json:"name" yaml:"name"`
	AppName string `json:"appName" yaml:"appName"`
	AppKey  string `json:"appKey" yaml:"appKey"`
	Version string `json:"version" yaml:"version"`
	Status  string `json:"status" yaml:"status"`
}
type CatalogApp struct {
	ID       uint     `json:"id"`
	Name     string   `json:"name"`
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Versions []string `json:"versions"`
}

type AppParam struct {
	EnvKey   string `json:"envKey"`
	Default  any    `json:"default"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}
type AppParams struct {
	FormFields []AppParam `json:"formFields"`
}
type AppDetail struct {
	ID      uint      `json:"id"`
	Version string    `json:"version"`
	Params  AppParams `json:"params"`
}
type Task struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	Operate     string `json:"operate" yaml:"operate"`
	Status      string `json:"status" yaml:"status"`
	ErrorMsg    string `json:"errorMsg" yaml:"errorMsg"`
	CurrentStep string `json:"currentStep" yaml:"currentStep"`
	CreatedAt   string `json:"createdAt" yaml:"createdAt"`
}
type NodeInfo struct {
	ID         uint   `json:"id" yaml:"id"`
	Name       string `json:"name" yaml:"name"`
	Addr       string `json:"addr" yaml:"addr"`
	Status     string `json:"status" yaml:"status"`
	Version    string `json:"version" yaml:"version"`
	LastOnline string `json:"lastOnline" yaml:"lastOnline"`
}
type ResourceService struct {
	Client *api.Client
	Node   string
}

func (s ResourceService) Websites(ctx context.Context, name string, page, size int) (Page[Website], error) {
	var p Page[Website]
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/websites/search", OperateNode: s.Node, Body: map[string]any{"page": page, "pageSize": size, "name": name, "orderBy": "created_at", "order": "descending"}}, &p)
	return p, e
}
func (s ResourceService) Containers(ctx context.Context, name, state string, page, size int) (Page[Container], error) {
	if state == "" {
		state = "all"
	}
	var p Page[Container]
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/containers/search", OperateNode: s.Node, Body: map[string]any{"page": page, "pageSize": size, "name": name, "state": state, "orderBy": "createdAt", "order": "descending"}}, &p)
	return p, e
}
func (s ResourceService) Apps(ctx context.Context, name string, page, size int) (Page[App], error) {
	var p Page[App]
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/apps/installed/search", OperateNode: s.Node, Body: map[string]any{"page": page, "pageSize": size, "name": name}}, &p)
	return p, e
}
func (s ResourceService) SearchApps(ctx context.Context, name string, page, size int) (Page[App], error) {
	var p Page[App]
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/apps/search", OperateNode: s.Node, Body: map[string]any{"page": page, "pageSize": size, "name": name, "showCurrentArch": true}}, &p)
	return p, e
}
func (s ResourceService) CatalogApp(ctx context.Context, key string) (CatalogApp, error) {
	var x CatalogApp
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodGet, Path: "/api/v2/apps/" + url.PathEscape(key), OperateNode: s.Node}, &x)
	return x, e
}
func (s ResourceService) AppDetail(ctx context.Context, a CatalogApp, version string) (AppDetail, error) {
	if version == "" && len(a.Versions) > 0 {
		version = a.Versions[0]
	}
	var x AppDetail
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodGet, Path: fmt.Sprintf("/api/v2/apps/detail/%d/%s/%s", a.ID, url.PathEscape(version), url.PathEscape(a.Type)), OperateNode: s.Node}, &x)
	return x, e
}
func (s ResourceService) InstallApp(ctx context.Context, detail AppDetail, name, taskID string, values map[string]string) (string, error) {
	params := map[string]any{}
	known := map[string]bool{}
	for _, p := range detail.Params.FormFields {
		known[p.EnvKey] = true
		v, ok := values[p.EnvKey]
		if ok {
			params[p.EnvKey] = v
		} else if p.Default != nil && fmt.Sprint(p.Default) != "" {
			params[p.EnvKey] = p.Default
		} else if p.Required {
			return "", fmt.Errorf("required app parameter %q is missing; provide --set %s=value", p.EnvKey, p.EnvKey)
		}
	}
	for k, v := range values {
		if !known[k] {
			return "", fmt.Errorf("unknown app parameter %q", k)
		}
		params[k] = v
	}
	var out App
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/apps/install", OperateNode: s.Node, Body: map[string]any{"appDetailId": detail.ID, "name": name, "params": params, "taskID": taskID, "advanced": true, "cpuQuota": 0, "memoryLimit": 0, "memoryUnit": "M", "allowPort": false, "pullImage": true, "restartPolicy": "always"}}, &out)
	return taskID, e
}
func (s ResourceService) Tasks(ctx context.Context, id string, page, size int) (Page[Task], error) {
	var p Page[Task]
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/logs/tasks/search", OperateNode: s.Node, Body: map[string]any{"page": page, "pageSize": size, "taskID": id}}, &p)
	return p, e
}
func (s ResourceService) Nodes(ctx context.Context) ([]NodeInfo, error) {
	var p []NodeInfo
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/core/nodes/list", Body: map[string]any{"type": "all"}}, &p)
	return p, e
}
func (s ResourceService) Operate(ctx context.Context, kind, id, op string) error {
	var path string
	var body any
	switch kind {
	case "website":
		n, e := strconv.ParseUint(id, 10, 64)
		if e != nil {
			return e
		}
		path = "/api/v2/websites/operate"
		body = map[string]any{"id": n, "operate": op}
	case "container":
		path = "/api/v2/containers/operate"
		body = map[string]any{"names": []string{id}, "operation": op}
	case "app":
		n, e := strconv.ParseUint(id, 10, 64)
		if e != nil {
			return e
		}
		path = "/api/v2/apps/installed/op"
		body = map[string]any{"installId": n, "operate": op}
	default:
		return fmt.Errorf("unsupported resource %s", kind)
	}
	return s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: path, OperateNode: s.Node, Body: body}, nil)
}
func (s ResourceService) ContainerLogs(ctx context.Context, name, since string, tail int, follow, timestamps bool, w io.Writer) error {
	q := url.Values{"container": {name}, "tail": {strconv.Itoa(tail)}, "follow": {strconv.FormatBool(follow)}, "timestamp": {strconv.FormatBool(timestamps)}}
	if since != "" {
		q.Set("since", since)
	}
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	go func() {
		e := s.Client.Stream(ctx, api.RequestOptions{Method: http.MethodGet, Path: "/api/v2/containers/search/log", Query: q, OperateNode: s.Node, Headers: http.Header{"Accept": {"text/event-stream"}}}, pw)
		_ = pw.CloseWithError(e)
		done <- e
	}()
	if e := DecodeSSE(pr, w); e != nil {
		_ = pr.CloseWithError(e)
		return e
	}
	return <-done
}
func StripSSELine(line string) string { return strings.TrimPrefix(line, "data: ") }

type WebsiteLog struct {
	Enable  bool   `json:"enable"`
	Content string `json:"content"`
	End     bool   `json:"end"`
	Path    string `json:"path"`
}

func (s ResourceService) WebsiteLogs(ctx context.Context, id uint, typ string, page, size int) (WebsiteLog, error) {
	if typ != "access" && typ != "error" {
		return WebsiteLog{}, fmt.Errorf("invalid website log type %q; expected access or error", typ)
	}
	var x WebsiteLog
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/websites/log/search", OperateNode: s.Node, Body: map[string]any{"id": id, "logType": typ + ".log", "page": page, "pageSize": size}}, &x)
	return x, e
}

type TaskLog struct {
	Lines      []string `json:"lines"`
	End        bool     `json:"end"`
	Total      int      `json:"total"`
	TotalLines int      `json:"totalLines"`
	TaskStatus string   `json:"taskStatus"`
}

func (s ResourceService) TaskLogs(ctx context.Context, id string, page, size int, latest bool) (TaskLog, error) {
	var x TaskLog
	e := s.Client.DoJSON(ctx, api.RequestOptions{Method: http.MethodPost, Path: "/api/v2/logs/tasks/read", OperateNode: s.Node, Body: map[string]any{"taskID": id, "page": page, "pageSize": size, "latest": latest}}, &x)
	return x, e
}
func DecodeSSE(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	buf := make([]byte, 64*1024)
	sc.Buffer(buf, 1024*1024)
	event := ""
	data := []string{}
	flush := func() error {
		if len(data) == 0 {
			return nil
		}
		msg := strings.Join(data, "\n")
		data = nil
		if event == "error" {
			return fmt.Errorf("container log stream failed: %s", msg)
		}
		_, e := fmt.Fprintln(w, msg)
		return e
	}
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if e := flush(); e != nil {
				return e
			}
			event = ""
			continue
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "data:") {
			data = append(data, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if e := sc.Err(); e != nil {
		return e
	}
	return flush()
}
