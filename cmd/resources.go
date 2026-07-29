package cmd

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/liyown/1panel-cli/internal/api"
	"github.com/liyown/1panel-cli/internal/resolver"
	"github.com/liyown/1panel-cli/internal/service"
	"github.com/liyown/1panel-cli/internal/waiter"
	"github.com/spf13/cobra"
)

func svc() (service.ResourceService, error) {
	c, e := client()
	return service.ResourceService{Client: c, Node: node}, e
}
func request(method, path string, body any) api.RequestOptions {
	return api.RequestOptions{Method: method, Path: path, Body: body, OperateNode: node}
}
func paging(c *cobra.Command) (*int, *int, *bool) {
	p, s, a := 1, 20, false
	c.Flags().IntVar(&p, "page", 1, "page")
	c.Flags().IntVar(&s, "page-size", 20, "page size")
	c.Flags().BoolVar(&a, "all", false, "fetch all pages")
	return &p, &s, &a
}
func websiteCmd() *cobra.Command {
	c := &cobra.Command{Use: "website"}
	var name, status string
	var page, pageSize int
	var all bool
	l := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		r, e := s.Websites(cmd.Context(), name, page, pageSize)
		if e != nil {
			return e
		}
		items := r.Items
		fetched := len(r.Items)
		if status != "" {
			items = filter(items, func(x service.Website) bool { return strings.EqualFold(x.Status, status) })
		}
		if all {
			for int64(fetched) < r.Total {
				page++
				x, e := s.Websites(cmd.Context(), name, page, pageSize)
				if e != nil {
					return e
				}
				if len(x.Items) == 0 {
					break
				}
				fetched += len(x.Items)
				next := x.Items
				if status != "" {
					next = filter(next, func(v service.Website) bool { return strings.EqualFold(v.Status, status) })
				}
				items = append(items, next...)
			}
		}
		return printer(cmd).Print(items)
	}}
	l.Flags().IntVar(&page, "page", 1, "page")
	l.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	l.Flags().BoolVar(&all, "all", false, "fetch all pages")
	l.Flags().StringVar(&name, "name", "", "name filter")
	l.Flags().StringVar(&status, "status", "", "status filter")
	c.AddCommand(l, websiteGet(), websiteOp("start"), websiteOp("stop"), websiteOp("restart"), websiteLogs())
	return c
}
func websiteResolve(cmd *cobra.Command, v string) (service.Website, error) {
	s, e := svc()
	if e != nil {
		return service.Website{}, e
	}
	if id, e := strconv.ParseUint(v, 10, 64); e == nil {
		var x service.Website
		e = s.Client.DoJSON(cmd.Context(), request("GET", fmt.Sprintf("/api/v2/websites/%d", id), nil), &x)
		return x, e
	}
	p, e := s.Websites(cmd.Context(), v, 1, 100)
	if e != nil {
		return service.Website{}, e
	}
	return resolver.Resolve(v, p.Items, func(x service.Website) string { return strconv.Itoa(int(x.ID)) }, func(x service.Website) string { return x.PrimaryDomain })
}
func websiteGet() *cobra.Command {
	return &cobra.Command{Use: "get <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := websiteResolve(cmd, a[0])
		if e != nil {
			return e
		}
		return printer(cmd).Print(x)
	}}
}
func websiteOp(op string) *cobra.Command {
	return &cobra.Command{Use: op + " <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := websiteResolve(cmd, a[0])
		if e != nil {
			return fmt.Errorf("failed to %s website %q: %w", op, a[0], e)
		}
		s, _ := svc()
		if e = s.Operate(cmd.Context(), "website", strconv.Itoa(int(x.ID)), op); e != nil {
			return fmt.Errorf("failed to %s website %q: %w", op, a[0], e)
		}
		return nil
	}}
}
func websiteLogs() *cobra.Command {
	var typ string
	var tail int
	var follow bool
	var since string
	c := &cobra.Command{Use: "logs <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		if follow {
			return fmt.Errorf("website log follow is not supported by the current 1Panel API")
		}
		if since != "" {
			return fmt.Errorf("website log --since is not supported by the current 1Panel API")
		}
		x, e := websiteResolve(cmd, a[0])
		if e != nil {
			return e
		}
		s, _ := svc()
		lines := []string{}
		for page := 1; page <= 10000; page++ {
			r, e := s.WebsiteLogs(cmd.Context(), x.ID, typ, page, max(tail, 500))
			if e != nil {
				return e
			}
			if r.Content != "" {
				lines = append(lines, strings.Split(r.Content, "\n")...)
				if len(lines) > tail {
					lines = lines[len(lines)-tail:]
				}
			}
			if r.End {
				break
			}
		}
		_, e = fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n"))
		return e
	}}
	c.Flags().StringVar(&typ, "type", "access", "access or error")
	c.Flags().IntVar(&tail, "tail", 200, "lines")
	c.Flags().BoolVar(&follow, "follow", false, "follow logs (unsupported by API)")
	c.Flags().StringVar(&since, "since", "", "time filter (unsupported by API)")
	return c
}

func containerCmd() *cobra.Command {
	c := &cobra.Command{Use: "container"}
	var name, state string
	var page, pageSize int
	var all bool
	l := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		r, e := s.Containers(cmd.Context(), name, state, page, pageSize)
		if e != nil {
			return e
		}
		items := r.Items
		if all {
			for int64(len(items)) < r.Total {
				page++
				x, e := s.Containers(cmd.Context(), name, state, page, pageSize)
				if e != nil {
					return e
				}
				if len(x.Items) == 0 {
					break
				}
				items = append(items, x.Items...)
			}
		}
		return printer(cmd).Print(items)
	}}
	l.Flags().IntVar(&page, "page", 1, "page")
	l.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	l.Flags().BoolVar(&all, "all", false, "fetch all pages")
	l.Flags().StringVar(&name, "name", "", "name filter")
	l.Flags().StringVar(&state, "state", "all", "state filter")
	c.AddCommand(l, containerGet(false), containerGet(true), containerStats(), containerOp("start"), containerOp("stop"), containerOp("restart"), containerLogs())
	return c
}
func containerResolve(cmd *cobra.Command, v string) (service.Container, error) {
	s, e := svc()
	if e != nil {
		return service.Container{}, e
	}
	if len(v) >= 12 && isHex(v) {
		var x service.Container
		e = s.Client.DoJSON(cmd.Context(), request("POST", "/api/v2/containers/info", map[string]any{"name": v}), &x)
		return x, e
	}
	p, e := s.Containers(cmd.Context(), v, "all", 1, 100)
	if e != nil {
		return service.Container{}, e
	}
	return resolver.Resolve(v, p.Items, func(x service.Container) string { return x.ID }, func(x service.Container) string { return x.Name })
}
func isHex(v string) bool {
	for _, r := range v {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return v != ""
}
func containerGet(inspect bool) *cobra.Command {
	use := "get"
	if inspect {
		use = "inspect"
	}
	return &cobra.Command{Use: use + " <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := containerResolve(cmd, a[0])
		if e != nil {
			return e
		}
		if !inspect {
			return printer(cmd).Print(x)
		}
		s, _ := svc()
		var out any
		e = s.Client.DoJSON(cmd.Context(), request("POST", "/api/v2/containers/inspect", map[string]any{"id": x.ID, "type": "container"}), &out)
		if e != nil {
			return e
		}
		return printer(cmd).Print(out)
	}}
}
func containerStats() *cobra.Command {
	return &cobra.Command{Use: "stats <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := containerResolve(cmd, a[0])
		if e != nil {
			return e
		}
		s, _ := svc()
		var out any
		e = s.Client.DoJSON(cmd.Context(), request("GET", "/api/v2/containers/stats/"+x.ID, nil), &out)
		if e != nil {
			return e
		}
		return printer(cmd).Print(out)
	}}
}
func containerOp(op string) *cobra.Command {
	return &cobra.Command{Use: op + " <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := containerResolve(cmd, a[0])
		if e != nil {
			return fmt.Errorf("failed to %s container %q: %w", op, a[0], e)
		}
		s, _ := svc()
		if e = s.Operate(cmd.Context(), "container", x.Name, op); e != nil {
			return fmt.Errorf("failed to %s container %q: %w", op, a[0], e)
		}
		return nil
	}}
}
func containerLogs() *cobra.Command {
	var tail int
	var follow, timestamps bool
	var since string
	c := &cobra.Command{Use: "logs <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := containerResolve(cmd, a[0])
		if e != nil {
			return e
		}
		s, _ := svc()
		return s.ContainerLogs(cmd.Context(), x.Name, since, tail, follow, timestamps, cmd.OutOrStdout())
	}}
	c.Flags().IntVar(&tail, "tail", 200, "lines")
	c.Flags().BoolVar(&follow, "follow", false, "follow")
	c.Flags().BoolVar(&timestamps, "timestamps", false, "timestamps")
	c.Flags().StringVar(&since, "since", "", "since")
	return c
}

func appCmd() *cobra.Command {
	c := &cobra.Command{Use: "app"}
	var page, pageSize int
	var all bool
	l := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		r, e := s.Apps(cmd.Context(), "", page, pageSize)
		if e != nil {
			return e
		}
		items := r.Items
		if all {
			for int64(len(items)) < r.Total {
				page++
				x, e := s.Apps(cmd.Context(), "", page, pageSize)
				if e != nil {
					return e
				}
				if len(x.Items) == 0 {
					break
				}
				items = append(items, x.Items...)
			}
		}
		return printer(cmd).Print(items)
	}}
	l.Flags().IntVar(&page, "page", 1, "page")
	l.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	l.Flags().BoolVar(&all, "all", false, "fetch all pages")
	search := &cobra.Command{Use: "search KEYWORD", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		r, e := s.SearchApps(cmd.Context(), a[0], 1, 100)
		if e != nil {
			return e
		}
		return printer(cmd).Print(r.Items)
	}}
	c.AddCommand(l, search, appGet(), appOp("start"), appOp("stop"), appOp("restart"), appInstall())
	return c
}
func appInstall() *cobra.Command {
	var name, version string
	var sets []string
	var wait bool
	c := &cobra.Command{Use: "install <app-key>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		if name == "" {
			return fmt.Errorf("--name is required")
		}
		values := map[string]string{}
		for _, x := range sets {
			k, v, ok := strings.Cut(x, "=")
			if !ok || k == "" {
				return fmt.Errorf("invalid --set %q, expected key=value", x)
			}
			values[k] = v
		}
		s, e := svc()
		if e != nil {
			return e
		}
		app, e := s.CatalogApp(cmd.Context(), a[0])
		if e != nil {
			return e
		}
		detail, e := s.AppDetail(cmd.Context(), app, version)
		if e != nil {
			return e
		}
		taskID := newTaskID()
		_, e = s.InstallApp(cmd.Context(), detail, name, taskID, values)
		if e != nil {
			return fmt.Errorf("failed to install app %q: %w", a[0], e)
		}
		if !wait {
			_, e = fmt.Fprintln(cmd.OutOrStdout(), taskID)
			return e
		}
		return waitForTask(cmd, taskID, 10*time.Minute, 2*time.Second, true)
	}}
	c.Flags().StringVar(&name, "name", "", "installation name")
	c.Flags().StringVar(&version, "version", "", "app version (default latest)")
	c.Flags().StringArrayVar(&sets, "set", nil, "parameter key=value (repeatable)")
	c.Flags().BoolVar(&wait, "wait", false, "wait for installation task")
	return c
}
func newTaskID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	s := hex.EncodeToString(b)
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func appResolve(cmd *cobra.Command, v string) (service.App, error) {
	s, e := svc()
	if e != nil {
		return service.App{}, e
	}
	if id, e := strconv.ParseUint(v, 10, 64); e == nil {
		var x service.App
		e = s.Client.DoJSON(cmd.Context(), request("GET", fmt.Sprintf("/api/v2/apps/installed/info/%d", id), nil), &x)
		return x, e
	}
	p, e := s.Apps(cmd.Context(), v, 1, 100)
	if e != nil {
		return service.App{}, e
	}
	return resolver.Resolve(v, p.Items, func(x service.App) string { return strconv.Itoa(int(x.ID)) }, func(x service.App) string { return x.Name })
}
func appGet() *cobra.Command {
	return &cobra.Command{Use: "get <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := appResolve(cmd, a[0])
		if e != nil {
			return e
		}
		return printer(cmd).Print(x)
	}}
}
func appOp(op string) *cobra.Command {
	return &cobra.Command{Use: op + " <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := appResolve(cmd, a[0])
		if e != nil {
			return fmt.Errorf("failed to %s app %q: %w", op, a[0], e)
		}
		s, _ := svc()
		if e = s.Operate(cmd.Context(), "app", strconv.Itoa(int(x.ID)), op); e != nil {
			return fmt.Errorf("failed to %s app %q: %w", op, a[0], e)
		}
		return nil
	}}
}

func taskCmd() *cobra.Command {
	c := &cobra.Command{Use: "task"}
	var page, pageSize int
	var all bool
	l := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		p, e := s.Tasks(cmd.Context(), "", page, pageSize)
		if e != nil {
			return e
		}
		items := p.Items
		if all {
			for int64(len(items)) < p.Total {
				page++
				x, e := s.Tasks(cmd.Context(), "", page, pageSize)
				if e != nil {
					return e
				}
				if len(x.Items) == 0 {
					break
				}
				items = append(items, x.Items...)
			}
		}
		return printer(cmd).Print(items)
	}}
	l.Flags().IntVar(&page, "page", 1, "page")
	l.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	l.Flags().BoolVar(&all, "all", false, "fetch all pages")
	c.AddCommand(l, taskGet(), taskLogs(), taskWait())
	return c
}
func taskResolve(cmd *cobra.Command, id string) (service.Task, error) {
	s, e := svc()
	if e != nil {
		return service.Task{}, e
	}
	p, e := s.Tasks(cmd.Context(), id, 1, 100)
	if e != nil {
		return service.Task{}, e
	}
	return resolver.Resolve(id, p.Items, func(x service.Task) string { return x.ID }, func(x service.Task) string { return x.Name })
}
func taskGet() *cobra.Command {
	return &cobra.Command{Use: "get <task-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		x, e := taskResolve(cmd, a[0])
		if e != nil {
			return e
		}
		return printer(cmd).Print(x)
	}}
}
func taskLogs() *cobra.Command {
	return &cobra.Command{Use: "logs <task-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		x, e := s.TaskLogs(cmd.Context(), a[0], 1, 500, true)
		if e != nil {
			return e
		}
		_, e = fmt.Fprintln(cmd.OutOrStdout(), strings.Join(x.Lines, "\n"))
		return e
	}}
}
func taskWait() *cobra.Command {
	var wait time.Duration
	var interval time.Duration
	var logs bool
	c := &cobra.Command{Use: "wait <task-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		return waitForTask(cmd, a[0], wait, interval, logs)
	}}
	c.Flags().DurationVar(&wait, "timeout", 10*time.Minute, "wait timeout")
	c.Flags().DurationVar(&interval, "interval", 2*time.Second, "poll interval")
	c.Flags().BoolVar(&logs, "logs", false, "print logs on failure")
	return c
}
func waitForTask(cmd *cobra.Command, id string, wait, interval time.Duration, logs bool) error {
	ctx, cancel := context.WithTimeout(cmd.Context(), wait)
	defer cancel()
	s, _ := svc()
	err := waiter.Wait(ctx, interval, func(fetchCtx context.Context) (waiter.TaskState, error) {
		p, e := s.Tasks(fetchCtx, id, 1, 100)
		if e != nil {
			return waiter.TaskState{}, e
		}
		x, e := resolver.Resolve(id, p.Items, func(v service.Task) string { return v.ID }, func(v service.Task) string { return v.Name })
		return waiter.TaskState{Status: x.Status, Message: x.ErrorMsg}, e
	})
	if ctx.Err() != nil {
		if cmd.Context().Err() != nil {
			return cmd.Context().Err()
		}
		return waiter.TimeoutError(id)
	}
	if err != nil && logs {
		l, _ := s.TaskLogs(cmd.Context(), id, 1, 500, true)
		fmt.Fprintln(cmd.ErrOrStderr(), strings.Join(l.Lines, "\n"))
	}
	return err
}

func nodeCmd() *cobra.Command {
	c := &cobra.Command{Use: "node"}
	list := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		x, e := s.Nodes(cmd.Context())
		if e != nil {
			return e
		}
		return printer(cmd).Print(x)
	}}
	get := &cobra.Command{Use: "get <name-or-id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		s, e := svc()
		if e != nil {
			return e
		}
		x, e := s.Nodes(cmd.Context())
		if e != nil {
			return e
		}
		n, e := resolver.Resolve(a[0], x, func(n service.NodeInfo) string { return strconv.Itoa(int(n.ID)) }, func(n service.NodeInfo) string { return n.Name })
		if e != nil {
			return e
		}
		return printer(cmd).Print(n)
	}}
	status := &cobra.Command{Use: "status <name-or-id>", Args: cobra.ExactArgs(1), RunE: get.RunE}
	c.AddCommand(list, get, status)
	return c
}
func filter[T any](x []T, keep func(T) bool) []T {
	r := []T{}
	for _, v := range x {
		if keep(v) {
			r = append(r, v)
		}
	}
	return r
}
