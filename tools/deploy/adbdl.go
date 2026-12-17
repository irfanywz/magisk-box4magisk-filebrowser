package main

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// platformToolsURL: unduhan resmi Google untuk OS ini.
func platformToolsURL() string {
	os := map[string]string{"windows": "windows", "darwin": "darwin", "linux": "linux"}[runtime.GOOS]
	if os == "" {
		os = "linux"
	}
	return "https://dl.google.com/android/repository/platform-tools-latest-" + os + ".zip"
}

func adbName() string {
	if runtime.GOOS == "windows" {
		return "adb.exe"
	}
	return "adb"
}

// findAdb: pakai -adb bila diberi path. Selain itu SELALU memakai adb milik proyek di folder
// platform-tools di dalam folder proyek, bukan adb di PATH, supaya versi client dan server
// adb sama dan tidak saling mematikan. Bila belum ada, platform-tools diunduh ke sana.
func findAdb(want, url string) (string, error) {
	if want != "adb" {
		return want, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := wd
	exe := filepath.Join(root, "platform-tools", adbName())
	if _, err := os.Stat(exe); err == nil {
		return exe, nil
	}
	step("adb proyek belum ada, mengunduh platform-tools dari Google (±10 MB) ke %s…", filepath.Dir(exe))
	if err := downloadZip(url, root); err != nil {
		return "", fmt.Errorf("unduh adb gagal: %v", err)
	}
	if _, err := os.Stat(exe); err != nil {
		return "", fmt.Errorf("adb tidak ada di dalam unduhan")
	}
	os.Chmod(exe, 0o755)
	return exe, nil
}

func downloadZip(url, dest string) error {
	cl := &http.Client{Timeout: 3 * time.Minute}
	resp, err := cl.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp("", "pt-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	return unzip(tmp.Name(), dest)
}

func unzip(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	base := filepath.Clean(dest) + string(os.PathSeparator)
	for _, f := range zr.File {
		p := filepath.Join(dest, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(p, base) { // cegah zip-slip
			return fmt.Errorf("jalur tidak aman di zip: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(p, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode()|0o600)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
