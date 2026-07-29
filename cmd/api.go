package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/liyown/1panel-cli/internal/api"
	"github.com/spf13/cobra"
)

var data, file string
var raw bool
var queries, headers []string

func apiCmd() *cobra.Command {
	c := &cobra.Command{Use: "api"}
	for _, methodName := range []string{"get", "post", "put", "patch", "delete"} {
		method := methodName
		c.AddCommand(&cobra.Command{Use: method + " PATH", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			if !strings.HasPrefix(args[0], "/") {
				return fmt.Errorf("API path must start with /")
			}
			cl, err := client()
			if err != nil {
				return err
			}
			var body any
			if data != "" && file != "" {
				return fmt.Errorf("--data and --file are mutually exclusive")
			}
			if data != "" {
				if err = json.Unmarshal([]byte(data), &body); err != nil {
					return err
				}
			}
			if file != "" {
				b, e := os.ReadFile(file)
				if e != nil {
					return e
				}
				if e = json.Unmarshal(b, &body); e != nil {
					return e
				}
			}
			q := url.Values{}
			for _, v := range queries {
				k, x, ok := strings.Cut(v, "=")
				if !ok {
					return fmt.Errorf("invalid --query %q, expected key=value", v)
				}
				q.Add(k, x)
			}
			h := http.Header{}
			for _, v := range headers {
				k, x, ok := strings.Cut(v, "=")
				if !ok {
					return fmt.Errorf("invalid --header %q, expected key=value", v)
				}
				if strings.EqualFold(k, "1Panel-Token") || strings.EqualFold(k, "1Panel-Timestamp") {
					return fmt.Errorf("authentication headers cannot be overridden")
				}
				h.Add(k, x)
			}
			o := api.RequestOptions{Method: strings.ToUpper(method), Path: args[0], Body: body, Query: q, Headers: h, OperateNode: node}
			if raw {
				return cl.Stream(cmd.Context(), o, cmd.OutOrStdout())
			}
			b, err := cl.DoRaw(cmd.Context(), o)
			if err != nil {
				return err
			}
			var v any
			if json.Unmarshal(b, &v) == nil {
				return printer(cmd).Print(v)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), string(b))
			return err
		}})
	}
	c.PersistentFlags().StringVar(&data, "data", "", "JSON body")
	c.PersistentFlags().StringVar(&file, "file", "", "request file")
	c.PersistentFlags().BoolVar(&raw, "raw", false, "raw response")
	c.PersistentFlags().StringArrayVar(&queries, "query", nil, "query key=value")
	c.PersistentFlags().StringArrayVar(&headers, "header", nil, "header key=value")
	return c
}
