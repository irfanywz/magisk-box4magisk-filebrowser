package main

import (
	_ "embed"
	"encoding/json"
	"io"
	"net"
	"net/http"
)

//go:embed web/index.html
var indexHTML []byte

const maxUpload = 64 << 20

func newAPI(root, pin string) http.Handler {
	files := Files{root}
	api := http.NewServeMux()
	reply := func(rw http.ResponseWriter, v any, err error) {
		if err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(v)
	}
	api.HandleFunc("GET /api/list", func(rw http.ResponseWriter, r *http.Request) {
		list, err := files.List(r.URL.Query().Get("path"))
		reply(rw, list, err)
	})
	api.HandleFunc("GET /api/file", func(rw http.ResponseWriter, r *http.Request) {
		f, err := files.Open(r.URL.Query().Get("path"))
		if err != nil {
			reply(rw, nil, err)
			return
		}
		defer f.Close()
		rw.Header().Set("Content-Type", "application/octet-stream")
		io.Copy(rw, f)
	})
	api.HandleFunc("PUT /api/file", func(rw http.ResponseWriter, r *http.Request) {
		err := files.Save(r.URL.Query().Get("path"), http.MaxBytesReader(rw, r.Body, maxUpload))
		reply(rw, true, err)
	})
	api.HandleFunc("POST /api/op", func(rw http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		reply(rw, true, files.Op(q.Get("do"), q.Get("path"), q.Get("to")))
	})
	api.HandleFunc("POST /api/box", func(rw http.ResponseWriter, r *http.Request) {
		out, err := runBox(root, r.URL.Query().Get("do"))
		if err != nil {
			out += "\ngagal: " + err.Error()
		}
		reply(rw, out, nil)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		rw.Write(indexHTML)
	})
	mux.Handle("/api/", requirePIN(pin, api))
	return guard(mux)
}

// guard: Host harus IP atau localhost (cegah DNS rebinding).
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && net.ParseIP(host) == nil {
			http.Error(rw, "ditolak", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r)
	})
}
