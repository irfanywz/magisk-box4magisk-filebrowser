// Daemon module. Identitas diisi tools/pack dari module.prop lewat -ldflags.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

var (
	appName = "dev"
	version = "dev"
)

func main() {
	data := flag.String("data", ".", "folder data")
	bind := flag.String("bind", "127.0.0.1", "alamat panel")
	port := flag.Int("port", 9091, "port panel")
	dns := flag.String("dns", "1.1.1.1:53", "server DNS (Android tidak punya /etc/resolv.conf)")
	flag.Parse()

	if w, err := newRotWriter(filepath.Join(*data, "app.log"), 1<<20, 2); err == nil {
		log.SetOutput(w)
	}
	setDNS(*dns)
	if err := os.WriteFile(filepath.Join(*data, "app.pid"), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		log.Fatal(err)
	}

	pin, err := loadPassword(filepath.Join(*data, "password"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	addr := net.JoinHostPort(*bind, strconv.Itoa(*port))
	srv := &http.Server{Addr: addr, Handler: newAPI("/data/adb/box", pin), ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("%s %s, panel di %s", appName, version, addr)

	code := 0
	select {
	case <-ctx.Done():
	case err := <-failed:
		log.Printf("panel gagal: %v", err)
		code = 1
	}
	srv.Close()
	log.Print("berhenti")
	os.Exit(code)
}

func setDNS(server string) {
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, server)
	}}
}
