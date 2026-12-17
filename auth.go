package main

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// loadPassword: isi file password, default "admin".
func loadPassword(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(b)) != "" {
		return strings.TrimSpace(string(b)), nil
	}
	return "admin", os.WriteFile(path, []byte("admin"), 0o600)
}

// requirePIN: password salah ditahan 1 detik secara bergiliran, jadi tidak bisa ditebak cepat.
func requirePIN(pin string, next http.Handler) http.Handler {
	var slow sync.Mutex
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Pin")), []byte(pin)) != 1 {
			slow.Lock()
			time.Sleep(time.Second)
			slow.Unlock()
			http.Error(rw, "password salah", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(rw, r)
	})
}
