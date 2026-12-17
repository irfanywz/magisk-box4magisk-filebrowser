package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeAdb: skrip sh yang mensimulasikan adb dan mencatat setiap pemanggilan ke log.
func fakeAdb(t *testing.T, body string) (dev, string) {
	t.Helper()
	dir := t.TempDir()
	logf := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\necho \"$*\" >> " + logf + "\n" + body
	p := filepath.Join(dir, "adb")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Skip("tidak bisa membuat skrip uji")
	}
	return dev{adb: p}, logf
}

func TestCheckDeviceOK(t *testing.T) {
	d, logf := fakeAdb(t, `case "$*" in
*get-state*) echo device;;
*"su -c 'id'"*) echo "uid=0(root) gid=0(root)";;
esac`)
	if err := d.checkDevice(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(logf)
	if !strings.Contains(string(b), "shell su -c 'id'") {
		t.Fatalf("perintah su harus satu argumen berkutip tunggal:\n%s", b)
	}
}

func TestCheckDeviceErrors(t *testing.T) {
	d, _ := fakeAdb(t, `echo "error: device unauthorized."; exit 1`)
	if err := d.checkDevice(); err == nil || !strings.Contains(err.Error(), "mengizinkan") {
		t.Fatalf("unauthorized: %v", err)
	}
	d, _ = fakeAdb(t, `case "$*" in *get-state*) echo device;; *) echo "su: not found"; exit 1;; esac`)
	if err := d.checkDevice(); err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("tanpa root: %v", err)
	}
	d, _ = fakeAdb(t, `echo "error: more than one device/emulator"; exit 1`)
	if err := d.checkDevice(); err == nil || !strings.Contains(err.Error(), "-serial") {
		t.Fatalf("banyak perangkat: %v", err)
	}
}

func TestSerialAndTimeout(t *testing.T) {
	d, logf := fakeAdb(t, `sleep 5`)
	d.serial = "ABC123"
	if _, err := d.run(300*time.Millisecond, "get-state"); err == nil || !strings.Contains(err.Error(), "batas waktu") {
		t.Fatalf("harus kena batas waktu: %v", err)
	}
	b, _ := os.ReadFile(logf)
	if !strings.HasPrefix(string(b), "-s ABC123 get-state") {
		t.Fatalf("serial tidak dipakai: %s", b)
	}
}

func TestWaitDaemonAndBoot(t *testing.T) {
	cnt := filepath.Join(t.TempDir(), "n")
	d, _ := fakeAdb(t, `case "$*" in
*getprop*) echo 1;;
*status*) n=$(cat `+cnt+` 2>/dev/null || echo 0); n=$((n+1)); echo $n > `+cnt+`; if [ $n -ge 2 ]; then echo "RUNNING pid=1"; else echo "mati"; fi;;
esac`)
	if err := d.waitBoot(10 * time.Second); err != nil {
		t.Fatal(err)
	}
	out, err := d.waitDaemon(20 * time.Second)
	if err != nil || !strings.Contains(out, "RUNNING") {
		t.Fatalf("%q %v", out, err)
	}
}

func TestWithoutGoCross(t *testing.T) {
	got := withoutGoCross([]string{"PATH=/x", "GOOS=linux", "GOARCH=arm64", "GOPATH=/g"})
	if strings.Join(got, ",") != "PATH=/x,GOPATH=/g" {
		t.Fatalf("%v", got)
	}
}

func TestFindAdbDownload(t *testing.T) {
	parent := t.TempDir()
	old, _ := os.Getwd()
	os.Chdir(parent)
	defer os.Chdir(old)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("platform-tools/" + adbName())
	w.Write([]byte("#!/bin/sh\n"))
	zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(buf.Bytes()) }))
	defer srv.Close()
	p, err := findAdb("adb", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(parent, "platform-tools", adbName())
	if p != want {
		t.Fatalf("harus di dalam folder proyek: %s != %s", p, want)
	}
	srv.Close() // kedua kali harus pakai yang sudah ada tanpa unduh
	if p2, err := findAdb("adb", srv.URL); err != nil || p2 != p {
		t.Fatalf("tidak memakai salinan yang ada: %v %v", p2, err)
	}
}

func TestUnzipRejectsSlip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../evil")
	w.Write([]byte("x"))
	zw.Close()
	f := filepath.Join(t.TempDir(), "a.zip")
	os.WriteFile(f, buf.Bytes(), 0o644)
	if err := unzip(f, filepath.Join(t.TempDir(), "d")); err == nil {
		t.Fatal("zip-slip harus ditolak")
	}
}

func TestDaemonBannerIgnored(t *testing.T) {
	d, _ := fakeAdb(t, `case "$*" in
*get-state*) printf '* daemon not running; starting now at tcp:5037\r\n* daemon started successfully\r\ndevice\r\n';;
*"su -c 'id'"*) echo "uid=0(root)";;
esac`)
	if err := d.checkDevice(); err != nil {
		t.Fatal(err)
	}
}
