package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(root, "a.yaml"), []byte("lama"), 0o644)
	os.WriteFile(filepath.Join(out, "rahasia"), []byte("x"), 0o644)
	os.Symlink(out, filepath.Join(root, "keluar"))
	os.Symlink(filepath.Join(out, "rahasia"), filepath.Join(root, "link"))
	h := newAPI(root, "admin")
	call := func(method, url, pin, body string) (int, string) {
		r := httptest.NewRequest(method, "http://127.0.0.1"+url, strings.NewReader(body))
		r.Header.Set("X-Pin", pin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	for _, c := range []struct {
		method, url, pin string
		want             int
	}{
		{"GET", "/api/list", "salah", 401},
		{"GET", "/api/list", "admin", 200},
		{"GET", "/api/file?path=keluar/rahasia", "admin", 400},
		{"GET", "/api/file?path=link", "admin", 400},
		{"GET", "/api/file?path=../../etc/passwd", "admin", 400},
		{"PUT", "/api/file?path=link", "admin", 400},
		{"POST", "/api/op?do=delete&path=", "admin", 400},
		{"PUT", "/api/file?path=a.yaml", "admin", 200},
	} {
		if code, body := call(c.method, c.url, c.pin, "baru"); code != c.want {
			t.Errorf("%s %s: %d, mau %d (%s)", c.method, c.url, code, c.want, body)
		}
	}
	for name, want := range map[string]string{"a.yaml": "baru", "a.yaml.bak": "lama"} {
		if b, _ := os.ReadFile(filepath.Join(root, name)); string(b) != want {
			t.Errorf("%s = %q", name, b)
		}
	}
}
