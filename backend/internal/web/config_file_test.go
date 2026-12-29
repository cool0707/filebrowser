package web

import "testing"

func TestCheckFailure(t *testing.T) {
	for output, want := range map[string]string{
		"2026/12/29 00:18:22 [INFO ] hi\nfilebrowser: error: http.port: in use\nmore": "http.port: in use",
		"2026/12/29 00:18:22 [INFO ] hi\n2026/12/29 00:18:22 \x1b[31m[FATAL] auth.go:12: LDAP server is required\x1b[0m\n": "LDAP server is required",
	} {
		if got := checkFailure(output); got != want {
			t.Errorf("got %q", got)
		}
	}
}
