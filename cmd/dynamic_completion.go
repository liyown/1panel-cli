package cmd

import (
	"context"
	"github.com/liyown/1panel-cli/internal/config"
	"github.com/spf13/cobra"
	"sort"
	"strconv"
	"strings"
	"time"
)

func installDynamicCompletions() {
	for _, group := range root.Commands() {
		for _, c := range group.Commands() {
			if !acceptsResource(c) {
				continue
			}
			kind := group.Name()
			c.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
				if len(args) > 0 {
					return nil, cobra.ShellCompDirectiveNoFileComp
				}
				return completionValues(kind, toComplete), cobra.ShellCompDirectiveNoFileComp
			}
		}
	}
}
func acceptsResource(c *cobra.Command) bool {
	switch c.Name() {
	case "get", "status", "start", "stop", "restart", "inspect", "stats", "logs", "wait", "use", "set", "remove":
		return true
	}
	return false
}
func completionValues(kind, prefix string) []string {
	if kind == "context" {
		f, e := config.Load(config.Path())
		if e != nil {
			return nil
		}
		r := []string{}
		for n := range f.Contexts {
			if strings.HasPrefix(n, prefix) {
				r = append(r, n)
			}
		}
		sort.Strings(r)
		return r
	}
	s, e := svc()
	if e != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r := []string{}
	switch kind {
	case "website":
		p, e := s.Websites(ctx, prefix, 1, 100)
		if e == nil {
			for _, x := range p.Items {
				r = append(r, x.PrimaryDomain)
			}
		}
	case "container":
		p, e := s.Containers(ctx, prefix, "all", 1, 100)
		if e == nil {
			for _, x := range p.Items {
				r = append(r, x.Name)
			}
		}
	case "app":
		p, e := s.Apps(ctx, prefix, 1, 100)
		if e == nil {
			for _, x := range p.Items {
				r = append(r, x.Name)
			}
		}
	case "task":
		p, e := s.Tasks(ctx, prefix, 1, 100)
		if e == nil {
			for _, x := range p.Items {
				r = append(r, x.ID)
			}
		}
	case "node":
		p, e := s.Nodes(ctx)
		if e == nil {
			for _, x := range p {
				r = append(r, x.Name, strconv.Itoa(int(x.ID)))
			}
		}
	}
	sort.Strings(r)
	return r
}
