package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/liyown/1panel-cli/internal/api"
	"github.com/liyown/1panel-cli/internal/config"
	"github.com/liyown/1panel-cli/internal/output"
	"github.com/liyown/1panel-cli/internal/waiter"
	"github.com/spf13/cobra"
)

var root *cobra.Command
var version = "dev"
var commit = "unknown"
var buildDate = "unknown"
var ctxName, server, key, node, outFmt, templateText string
var timeout time.Duration
var insecure, quiet bool
var noColor, debug bool

func init() {
	root = &cobra.Command{Use: "1p", Short: "Remote 1Panel V2 command line client", SilenceUsage: true, SilenceErrors: true, RunE: func(c *cobra.Command, _ []string) error { return c.Help() }}
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if w := config.CredentialPermissionWarning(); w != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), w)
		}
		if !root.PersistentFlags().Changed("server") && server == "" {
			server = os.Getenv("ONEPANEL_BASE_URL")
		}
		if !cmd.Flags().Changed("api-key") && key == "" {
			key = os.Getenv("ONEPANEL_API_KEY")
		}
		if !cmd.Flags().Changed("node") && node == "" {
			node = os.Getenv("ONEPANEL_NODE")
		}
		if !cmd.Flags().Changed("output") && os.Getenv("ONEPANEL_OUTPUT") != "" {
			outFmt = os.Getenv("ONEPANEL_OUTPUT")
		}
		if outFmt != "table" && outFmt != "json" && outFmt != "yaml" && outFmt != "name" && outFmt != "template" && !strings.HasPrefix(outFmt, "template=") {
			return fmt.Errorf("unsupported output format %q", outFmt)
		}
		if !cmd.Flags().Changed("timeout") && os.Getenv("ONEPANEL_TIMEOUT") != "" {
			d, e := time.ParseDuration(os.Getenv("ONEPANEL_TIMEOUT"))
			if e != nil {
				return fmt.Errorf("invalid ONEPANEL_TIMEOUT: %w", e)
			}
			timeout = d
		}
		if !cmd.Flags().Changed("insecure-skip-tls-verify") && os.Getenv("ONEPANEL_INSECURE_SKIP_TLS_VERIFY") != "" {
			v, e := strconv.ParseBool(os.Getenv("ONEPANEL_INSECURE_SKIP_TLS_VERIFY"))
			if e != nil {
				return fmt.Errorf("invalid ONEPANEL_INSECURE_SKIP_TLS_VERIFY: %w", e)
			}
			insecure = v
		}
		return nil
	}
	p := root.PersistentFlags()
	p.StringVar(&ctxName, "context", "", "context name")
	p.StringVar(&server, "server", "", "1Panel server URL")
	p.StringVar(&key, "api-key", "", "API key")
	p.StringVar(&node, "node", "", "target node")
	p.DurationVar(&timeout, "timeout", 0, "request timeout")
	p.StringVarP(&outFmt, "output", "o", "table", "output format")
	p.StringVar(&templateText, "template", "", "Go template")
	p.BoolVar(&insecure, "insecure-skip-tls-verify", false, "skip TLS verification")
	p.BoolVar(&quiet, "quiet", false, "suppress progress")
	p.BoolVar(&noColor, "no-color", false, "disable color")
	p.BoolVar(&debug, "debug", false, "enable debug diagnostics")
	root.AddCommand(versionCmd(), contextCmd(), apiCmd(), nodeCmd(), websiteCmd(), containerCmd(), appCmd(), taskCmd(), completionCmd())
	installDynamicCompletions()
}
func Execute() error                           { return root.Execute() }
func ExecuteContext(ctx context.Context) error { return root.ExecuteContext(ctx) }
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if strings.Contains(strings.ToLower(err.Error()), "not found") {
		return 6
	}
	var tf *waiter.TaskError
	if errors.As(err, &tf) {
		return 8
	}
	if errors.Is(err, context.Canceled) {
		return 130
	}
	var ae *api.APIError
	if errors.As(err, &ae) {
		if ae.StatusCode == 401 {
			return 3
		}
		return 5
	}
	if strings.Contains(err.Error(), "ambiguous") {
		return 7
	}
	if strings.Contains(err.Error(), "requires") || strings.Contains(err.Error(), "unknown flag") || strings.Contains(err.Error(), "invalid argument") || strings.Contains(err.Error(), "unsupported output") {
		return 2
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return 4
	}
	low := strings.ToLower(err.Error())
	if strings.Contains(low, "context") || strings.Contains(low, "credential") || strings.Contains(low, "api key") || strings.Contains(low, "server and") {
		return 3
	}
	return 1
}
func client() (*api.Client, error) {
	f, e := config.Load(config.Path())
	if e != nil {
		return nil, e
	}
	cn := ctxName
	if cn == "" {
		cn = os.Getenv("ONEPANEL_CONTEXT")
	}
	c, e := f.Resolve(cn)
	if e != nil && server == "" {
		return nil, e
	}
	if server == "" {
		server = c.Server
	}
	if key == "" {
		key = os.Getenv("ONEPANEL_API_KEY")
	}
	if key == "" {
		key, _ = config.LoadCredential(c.Credential)
	}
	if server == "" || key == "" {
		return nil, fmt.Errorf("server and API key are required (configure a context or ONEPANEL_* environment variables)")
	}
	if node == "" {
		node = os.Getenv("ONEPANEL_NODE")
	}
	if node == "" {
		node = c.DefaultNode
	}
	if timeout == 0 {
		timeout = time.Duration(c.Timeout)
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	if !root.PersistentFlags().Changed("insecure-skip-tls-verify") && os.Getenv("ONEPANEL_INSECURE_SKIP_TLS_VERIFY") == "" {
		insecure = c.Insecure
	}
	return api.New(api.ClientConfig{BaseURL: server, APIKey: key, DefaultNode: node, Timeout: timeout, InsecureTLS: insecure, UserAgent: "1panel-cli/" + version}), nil
}
func printer(cmd *cobra.Command) output.Printer {
	f, t := outFmt, templateText
	if strings.HasPrefix(f, "template=") {
		t = strings.TrimPrefix(f, "template=")
		f = "template"
	}
	return output.Printer{Format: f, Template: t, Out: cmd.OutOrStdout()}
}
func versionCmd() *cobra.Command {
	var remote bool
	c := &cobra.Command{Use: "version", RunE: func(cmd *cobra.Command, _ []string) error {
		if remote {
			cl, e := client()
			if e != nil {
				return e
			}
			var settings, coreSettings, capabilities, current any
			if e = cl.DoJSON(cmd.Context(), api.RequestOptions{Method: "POST", Path: "/api/v2/settings/search", OperateNode: node, Body: map[string]any{}}, &settings); e != nil {
				return fmt.Errorf("failed to query 1Panel server version: %w", e)
			}
			_ = cl.DoJSON(cmd.Context(), api.RequestOptions{Method: "POST", Path: "/api/v2/core/settings/search/base", Body: map[string]any{}}, &coreSettings)
			_ = cl.DoJSON(cmd.Context(), api.RequestOptions{Method: "GET", Path: "/api/v2/settings/search/available", OperateNode: node}, &capabilities)
			_ = cl.DoJSON(cmd.Context(), api.RequestOptions{Method: "GET", Path: "/api/v2/dashboard/current/node", OperateNode: node}, &current)
			return printer(cmd).Print(struct {
				CLIVersion   string `json:"cliVersion"`
				GitCommit    string `json:"gitCommit"`
				BuildDate    string `json:"buildDate"`
				GoVersion    string `json:"goVersion"`
				APIVersion   string `json:"apiVersion"`
				Core         any    `json:"core"`
				Agent        any    `json:"agent"`
				Capabilities any    `json:"capabilities"`
				CurrentNode  any    `json:"currentNode"`
			}{version, commit, buildDate, runtimeVersion(), "v2", coreSettings, settings, capabilities, current})
		}
		_, e := fmt.Fprintln(cmd.OutOrStdout(), "CLI Version: "+version+"\nGit Commit: "+commit+"\nBuild Date: "+buildDate+"\nGo Version: "+runtimeVersion())
		return e
	}}
	c.Flags().BoolVar(&remote, "server", false, "include 1Panel server information")
	return c
}
func runtimeVersion() string { return runtime.Version() }
func contextCmd() *cobra.Command {
	c := &cobra.Command{Use: "context"}
	c.AddCommand(contextAdd(), contextList(), contextGet(), contextSet(), contextRemove(), contextUse(), &cobra.Command{Use: "current", RunE: func(cmd *cobra.Command, _ []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		_, e = fmt.Fprintln(cmd.OutOrStdout(), f.Current)
		return e
	}})
	return c
}
func contextAdd() *cobra.Command {
	var s, ak string
	var stdin, ins bool
	var dn string
	var to time.Duration
	c := &cobra.Command{Use: "add NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		if stdin && ak != "" {
			return fmt.Errorf("--api-key and --api-key-stdin are mutually exclusive")
		}
		if ak != "" && !stdin {
			fmt.Fprintln(cmd.ErrOrStderr(), "warning: --api-key may be recorded in shell history; prefer --api-key-stdin")
		}
		if stdin {
			b, readErr := io.ReadAll(cmd.InOrStdin())
			if readErr != nil {
				return readErr
			}
			ak = strings.TrimSpace(string(b))
		}
		if s == "" || ak == "" {
			return fmt.Errorf("--server and API key are required")
		}
		u, parseErr := url.Parse(s)
		if parseErr != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("invalid --server URL %q", s)
		}
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		if f.Contexts == nil {
			f.Contexts = map[string]config.Context{}
		}
		f.Contexts[a[0]] = config.Context{Server: s, Credential: a[0], DefaultNode: dn, Timeout: config.Duration(to), Insecure: ins}
		if e = config.StoreCredential(a[0], ak); e != nil {
			return e
		}
		if f.Current == "" {
			f.Current = a[0]
		}
		return f.Save(config.Path())
	}}
	c.Flags().StringVar(&s, "server", "", "server")
	c.Flags().StringVar(&ak, "api-key", "", "API key")
	c.Flags().BoolVar(&stdin, "api-key-stdin", false, "read API key from stdin")
	c.Flags().BoolVar(&ins, "insecure-skip-tls-verify", false, "skip TLS")
	c.Flags().StringVar(&dn, "default-node", "", "default node")
	c.Flags().DurationVar(&to, "timeout", 30*time.Second, "timeout")
	return c
}
func contextGet() *cobra.Command {
	return &cobra.Command{Use: "get NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		x, ok := f.Contexts[a[0]]
		if !ok {
			return fmt.Errorf("context %q not found", a[0])
		}
		return printer(cmd).Print(x)
	}}
}
func contextRemove() *cobra.Command {
	return &cobra.Command{Use: "remove NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		if _, ok := f.Contexts[a[0]]; !ok {
			return fmt.Errorf("context %q not found", a[0])
		}
		delete(f.Contexts, a[0])
		if f.Current == a[0] {
			f.Current = ""
		}
		if e = f.Save(config.Path()); e != nil {
			return e
		}
		return config.DeleteCredential(a[0])
	}}
}
func contextSet() *cobra.Command {
	var dn string
	var to time.Duration
	var ins bool
	c := &cobra.Command{Use: "set NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		x, ok := f.Contexts[a[0]]
		if !ok {
			return fmt.Errorf("context %q not found", a[0])
		}
		if cmd.Flags().Changed("default-node") {
			x.DefaultNode = dn
		}
		if cmd.Flags().Changed("timeout") {
			x.Timeout = config.Duration(to)
		}
		if cmd.Flags().Changed("insecure-skip-tls-verify") {
			x.Insecure = ins
		}
		f.Contexts[a[0]] = x
		return f.Save(config.Path())
	}}
	c.Flags().StringVar(&dn, "default-node", "", "default node")
	c.Flags().DurationVar(&to, "timeout", 30*time.Second, "timeout")
	c.Flags().BoolVar(&ins, "insecure-skip-tls-verify", false, "skip TLS verification")
	return c
}
func contextList() *cobra.Command {
	return &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, _ []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		type row struct {
			Name    string
			Server  string
			Current bool
		}
		r := []row{}
		for n, c := range f.Contexts {
			r = append(r, row{n, c.Server, n == f.Current})
		}
		sort.Slice(r, func(i, j int) bool { return r[i].Name < r[j].Name })
		return printer(cmd).Print(r)
	}}
}
func contextUse() *cobra.Command {
	return &cobra.Command{Use: "use NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, a []string) error {
		f, e := config.Load(config.Path())
		if e != nil {
			return e
		}
		if _, ok := f.Contexts[a[0]]; !ok {
			return fmt.Errorf("context %q not found", a[0])
		}
		f.Current = a[0]
		return f.Save(config.Path())
	}}
}
