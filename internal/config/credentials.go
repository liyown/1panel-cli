package config

import (
	"fmt"
	"github.com/zalando/go-keyring"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
)

const keyringService = "1panel-cli"

func StoreCredential(name, key string) error {
	if e := keyring.Set(keyringService, name, key); e == nil {
		return nil
	}
	m, _ := loadCredentialFile()
	if m == nil {
		m = map[string]string{}
	}
	m[name] = key
	return saveCredentialFile(m)
}
func LoadCredential(name string) (string, error) {
	if v, e := keyring.Get(keyringService, name); e == nil {
		return v, nil
	}
	m, e := loadCredentialFile()
	if e != nil {
		return "", e
	}
	v, ok := m[name]
	if !ok {
		return "", fmt.Errorf("credential %q not found", name)
	}
	return v, nil
}
func DeleteCredential(name string) error {
	_ = keyring.Delete(keyringService, name)
	m, e := loadCredentialFile()
	if e != nil {
		return nil
	}
	delete(m, name)
	return saveCredentialFile(m)
}
func credentialPath() string { return filepath.Join(filepath.Dir(Path()), "credentials.yaml") }
func CredentialPermissionWarning() string {
	if st, e := os.Stat(credentialPath()); e == nil && st.Mode().Perm()&0077 != 0 {
		return fmt.Sprintf("warning: credential file %s permissions are %04o; expected 0600", credentialPath(), st.Mode().Perm())
	}
	return ""
}
func loadCredentialFile() (map[string]string, error) {
	p := credentialPath()
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return map[string]string{}, nil
	}
	if e != nil {
		return nil, e
	}
	m := map[string]string{}
	return m, yaml.Unmarshal(b, &m)
}
func saveCredentialFile(m map[string]string) error {
	if e := os.MkdirAll(filepath.Dir(credentialPath()), 0700); e != nil {
		return e
	}
	b, e := yaml.Marshal(m)
	if e != nil {
		return e
	}
	if e = os.WriteFile(credentialPath(), b, 0600); e != nil {
		return e
	}
	return os.Chmod(credentialPath(), 0600)
}
