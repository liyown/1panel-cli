package output

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

type Printer struct {
	Format   string
	Template string
	Out      io.Writer
}

func (p Printer) Print(v any) error {
	if p.Out == nil {
		p.Out = io.Discard
	}
	switch {
	case p.Format == "json":
		e := json.NewEncoder(p.Out)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		return e.Encode(v)
	case p.Format == "yaml":
		b, e := yaml.Marshal(v)
		if e == nil {
			_, e = p.Out.Write(b)
		}
		return e
	case p.Format == "name":
		return names(p.Out, v)
	case p.Format == "template":
		t, e := template.New("output").Parse(p.Template)
		if e != nil {
			return e
		}
		return t.Execute(p.Out, v)
	case p.Format == "table" || p.Format == "":
		return table(p.Out, v)
	default:
		return fmt.Errorf("unsupported output format %q", p.Format)
	}
}
func names(w io.Writer, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Struct {
		s := reflect.MakeSlice(reflect.SliceOf(rv.Type()), 0, 1)
		rv = reflect.Append(s, rv)
	}
	if rv.Kind() != reflect.Slice {
		_, e := fmt.Fprintln(w, v)
		return e
	}
	for i := 0; i < rv.Len(); i++ {
		x := rv.Index(i)
		if x.Kind() == reflect.Ptr {
			x = x.Elem()
		}
		if x.Kind() != reflect.Struct {
			fmt.Fprintln(w, x.Interface())
			continue
		}
		n := x.FieldByName("Name")
		if !n.IsValid() {
			n = x.FieldByName("PrimaryDomain")
		}
		if n.IsValid() {
			fmt.Fprintln(w, n.Interface())
		} else {
			fmt.Fprintln(w, x.Interface())
		}
	}
	return nil
}
func table(w io.Writer, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Struct {
		s := reflect.MakeSlice(reflect.SliceOf(rv.Type()), 0, 1)
		rv = reflect.Append(s, rv)
	}
	if rv.Kind() != reflect.Slice {
		_, e := fmt.Fprintln(w, v)
		return e
	}
	if rv.Len() == 0 {
		return nil
	}
	first := rv.Index(0)
	if first.Kind() == reflect.Ptr {
		first = first.Elem()
	}
	if first.Kind() != reflect.Struct {
		return names(w, v)
	}
	typ := first.Type()
	headers := []string{}
	idx := []int{}
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath == "" {
			headers = append(headers, strings.ToUpper(typ.Field(i).Name))
			idx = append(idx, i)
		}
	}
	fmt.Fprintln(w, strings.Join(headers, "\t"))
	for i := 0; i < rv.Len(); i++ {
		x := rv.Index(i)
		if x.Kind() == reflect.Ptr {
			x = x.Elem()
		}
		vals := make([]string, len(idx))
		for j, k := range idx {
			vals[j] = fmt.Sprint(x.Field(k).Interface())
		}
		fmt.Fprintln(w, strings.Join(vals, "\t"))
	}
	return nil
}
