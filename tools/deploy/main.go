// Pasang module ke HP: go run ./tools/deploy [-reboot] [-nopack] [-serial X] [-adb path]
package main

import (
	"app/tools/prop"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

var ctl string // diisi dari module.prop

type dev struct {
	adb    string
	serial string
}

// run menjalankan adb dengan batas waktu; mengembalikan keluaran gabungan (stdout+stderr).
func (d dev) run(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var a []string
	if d.serial != "" {
		a = append(a, "-s", d.serial)
	}
	a = append(a, args...)
	out, err := exec.CommandContext(ctx, d.adb, a...).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), fmt.Errorf("melewati batas waktu %v", timeout)
	}
	return cleanOut(string(out)), err
}

// cleanOut membuang baris info server adb ("* daemon not running; starting now", "* daemon started successfully")
// dan spasi/CR, supaya tidak ikut terbaca sebagai hasil perintah.
func cleanOut(s string) string {
	var keep []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "* daemon") {
			continue
		}
		keep = append(keep, l)
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}

// su menjalankan perintah sebagai root. Perintah dikirim sebagai SATU argumen berkutip tunggal supaya
// tidak rusak oleh adb di Windows (lihat L-006).
func (d dev) su(timeout time.Duration, cmd string) (string, error) {
	return d.run(timeout, "shell", "su -c '"+cmd+"'")
}

func step(format string, a ...interface{}) { fmt.Printf("• "+format+"\n", a...) }

func die(msg string, hint string) {
	fmt.Println("\nGAGAL:", msg)
	if hint != "" {
		fmt.Println("Saran:", hint)
	}
	os.Exit(1)
}

// withoutGoCross membuang GOOS/GOARCH dari lingkungan supaya `go run ./tools/pack` berjalan di host (lihat L-001).
func withoutGoCross(env []string) []string {
	var out []string
	for _, e := range env {
		if strings.HasPrefix(e, "GOOS=") || strings.HasPrefix(e, "GOARCH=") {
			continue
		}
		out = append(out, e)
	}
	return out
}

func pack() error {
	c := exec.Command("go", "run", "./tools/pack")
	c.Env = withoutGoCross(os.Environ())
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}

// checkDevice memastikan tepat satu perangkat siap dan shell root tersedia.
func (d dev) checkDevice() error {
	d.run(30*time.Second, "start-server")
	// Setelah server adb baru (re)start, HP bisa sebentar "offline"; coba beberapa kali.
	var out string
	var err error
	for i := 0; i < 8; i++ {
		out, err = d.run(15*time.Second, "get-state")
		if err == nil && out == "device" {
			break
		}
		if strings.Contains(out, "unauthorized") || strings.Contains(out, "more than one") {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil || out != "device" {
		if strings.Contains(out, "unauthorized") {
			return errors.New("HP belum mengizinkan debugging dari PC ini (cek dialog di layar HP)")
		}
		if strings.Contains(out, "more than one") {
			return errors.New("lebih dari satu perangkat adb, tambahkan -serial")
		}
		return fmt.Errorf("HP tidak terdeteksi oleh adb (%s)", firstLine(out))
	}
	fmt.Println("  (bila HP menampilkan dialog Superuser Magisk untuk shell, tekan Izinkan dalam 60 detik)")
	out, err = d.su(60*time.Second, "id")
	if err != nil || !strings.Contains(out, "uid=0") {
		return fmt.Errorf("shell root tidak tersedia (keluaran: %q). Izinkan root untuk shell di aplikasi Magisk (tab Superuser), lalu ulangi", firstLine(out))
	}
	return nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// waitBoot menunggu HP muncul lagi di adb dan sys.boot_completed=1.
func (d dev) waitBoot(limit time.Duration) error {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if out, err := d.run(10*time.Second, "shell", "getprop sys.boot_completed"); err == nil && strings.TrimSpace(out) == "1" {
			return nil
		}
		time.Sleep(3 * time.Second)
	}
	return errors.New("HP tidak selesai boot dalam batas waktu")
}

// waitDaemon menunggu ctl.sh status melaporkan RUNNING.
func (d dev) waitDaemon(limit time.Duration) (string, error) {
	end := time.Now().Add(limit)
	var last string
	for time.Now().Before(end) {
		out, _ := d.su(15*time.Second, "sh "+ctl+" status")
		last = out
		if strings.Contains(out, "RUNNING") {
			return out, nil
		}
		time.Sleep(3 * time.Second)
	}
	return last, errors.New("daemon belum RUNNING dalam batas waktu")
}

func main() {
	adb := flag.String("adb", "adb", "perintah/path adb")
	serial := flag.String("serial", "", "serial perangkat adb (bila lebih dari satu)")
	zipFlag := flag.String("zip", "", "zip module (default dari module.prop)")
	nopack := flag.Bool("nopack", false, "jangan bangun ulang zip")
	reboot := flag.Bool("reboot", false, "reboot HP setelah pasang dan tunggu daemon hidup")
	bootWait := flag.Duration("bootwait", 4*time.Minute, "batas tunggu boot")
	flag.Parse()
	m, err := prop.Load(prop.Path)
	if err != nil {
		die(err.Error(), "jalankan dari root proyek")
	}
	zip := *zipFlag
	if zip == "" {
		zip = m.Zip()
	}
	remoteZip := "/sdcard/Download/" + m.ID + ".zip"
	ctl = "/data/adb/modules/" + m.ID + "/ctl.sh"
	adbPath, err := findAdb(*adb, platformToolsURL())
	if err != nil {
		die(err.Error(), "pasang adb manual (platform-tools) lalu pakai -adb path\\adb.exe")
	}
	d := dev{adb: adbPath, serial: *serial}

	if !*nopack {
		step("membangun zip…")
		if err := pack(); err != nil {
			die("pembangunan zip gagal: "+err.Error(), "jalankan dari root proyek dan pastikan Go terpasang")
		}
	}
	if _, err := os.Stat(zip); err != nil {
		die("zip tidak ditemukan: "+zip, "jalankan tanpa -nopack")
	}
	step("memeriksa HP dan root…")
	if err := d.checkDevice(); err != nil {
		die(err.Error(), "pastikan kabel USB, USB debugging aktif, dan adb devices menampilkan 'device'")
	}
	step("mengirim zip ke %s…", remoteZip)
	if out, err := d.run(2*time.Minute, "push", zip, remoteZip); err != nil {
		die("adb push gagal: "+out, "")
	}
	step("memasang modul lewat Magisk…")
	out, err := d.su(2*time.Minute, "magisk --install-module "+remoteZip)
	fmt.Println(indent(out))
	if err != nil {
		die("pemasangan modul gagal: "+err.Error(), "cek keluaran di atas; pastikan Magisk terpasang dan root diizinkan")
	}
	if !*reboot {
		fmt.Println("\nModul terpasang. Versi baru aktif setelah HP reboot: ulangi dengan -reboot, atau reboot manual.")
		return
	}
	step("reboot HP…")
	d.run(15*time.Second, "reboot")
	time.Sleep(8 * time.Second) // beri waktu HP benar-benar mati sebelum menunggu
	if _, err := d.run(*bootWait, "wait-for-device"); err != nil {
		die("HP tidak kembali ke adb: "+err.Error(), "")
	}
	step("menunggu boot selesai…")
	if err := d.waitBoot(*bootWait); err != nil {
		die(err.Error(), "")
	}
	step("menunggu daemon hidup…")
	st, err := d.waitDaemon(2 * time.Minute)
	fmt.Println(indent(st))
	if err != nil {
		die(err.Error(), "lihat log: adb shell su -c 'sh "+ctl+" log 50'")
	}
	fmt.Println("\nSelesai. Buka panel lewat tombol Action module di Magisk.")
}

func indent(s string) string {
	if s == "" {
		return ""
	}
	return "    " + strings.ReplaceAll(s, "\n", "\n    ")
}
