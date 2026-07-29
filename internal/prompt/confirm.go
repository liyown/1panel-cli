package prompt

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func Confirm(in io.Reader, out io.Writer, message string, tty bool, yes bool) (bool, error) {
	if yes {
		return true, nil
	}
	if !tty {
		return false, fmt.Errorf("confirmation required in non-interactive mode; use --yes")
	}
	if _, e := fmt.Fprintf(out, "%s\nContinue? [y/N] ", message); e != nil {
		return false, e
	}
	s := bufio.NewScanner(in)
	if !s.Scan() {
		return false, s.Err()
	}
	v := strings.ToLower(strings.TrimSpace(s.Text()))
	return v == "y" || v == "yes", nil
}
