package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Context struct {
	Server      string   `yaml:"server"`
	Credential  string   `yaml:"credential"`
	DefaultNode string   `yaml:"default-node,omitempty"`
	Timeout     Duration `yaml:"timeout,omitempty"`
	Insecure    bool     `yaml:"insecure-skip-tls-verify,omitempty"`
}
type File struct {
	Current  string             `yaml:"current-context,omitempty"`
	Contexts map[string]Context `yaml:"contexts,omitempty"`
}
type Duration time.Duration

func (d Duration) IsZero() bool { return d == 0 }

func (d Duration) MarshalYAML() (any, error) {
	if d == 0 {
		return "", nil
	}
	return time.Duration(d).String(), nil
}
func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	if n.Value == "" {
		*d = 0
		return nil
	}
	v, e := time.ParseDuration(n.Value)
	*d = Duration(v)
	return e
}

func Path() string {
	if p := os.Getenv("ONEPANEL_CONFIG"); p != "" {
		return p
	}
	if p, err := os.UserConfigDir(); err == nil {
		return filepath.Join(p, "1panel", "config.yaml")
	}
	return filepath.Join(".", ".1panel", "config.yaml")
}
func Load(path string) (File, error) {
	var f File
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		f.Contexts = map[string]Context{}
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err = yaml.Unmarshal(b, &f); err != nil {
		return f, err
	}
	if f.Contexts == nil {
		f.Contexts = map[string]Context{}
	}
	return f, nil
}
func (f File) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		return err
	}
	return os.Chmod(path, 0600)
}
func (f File) Resolve(name string) (Context, error) {
	if name == "" {
		name = f.Current
	}
	c, ok := f.Contexts[name]
	if !ok {
		return c, fmt.Errorf("context %q not found", name)
	}
	return c, nil
}

var ErrNoContext = errors.New("no context configured")
