// Bangun zip module: go run ./tools/pack (dari root proyek). Hasil di dist/.
package main

import (
	"app/tools/prop"
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// addFile menulis satu file; script dipaksa LF supaya aman diedit di Windows.
func addFile(zw *zip.Writer, name, src string, mode os.FileMode, text bool) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if text {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	h := &zip.FileHeader{Name: name, Method: zip.Deflate}
	h.SetMode(mode)
	w, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func fail(msg string, err error) {
	fmt.Println(msg, err)
	os.Exit(1)
}

func main() {
	m, err := prop.Load(prop.Path)
	if err != nil {
		fail("gagal:", err)
	}
	fmt.Println("build", m.Name, m.Version, "(linux/arm64)")
	bin := filepath.Join(os.TempDir(), m.ID+"-arm64")
	ld := fmt.Sprintf("-s -w -X 'main.appName=%s' -X 'main.version=%s'", m.Name, m.Version)
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", ld, "-o", bin, ".")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail("build gagal:", err)
	}
	if err := os.MkdirAll("dist", 0o755); err != nil {
		fail("gagal membuat dist:", err)
	}
	f, err := os.Create(m.Zip())
	if err != nil {
		fail("gagal membuat zip:", err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	root := filepath.Join("deploy", "magisk")
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		mode := os.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") || strings.HasSuffix(name, "update-binary") {
			mode = 0o755
		}
		return addFile(zw, name, p, mode, true)
	})
	if err != nil {
		fail("gagal membaca deploy/magisk:", err)
	}
	if err := addFile(zw, "bin/"+m.ID, bin, 0o755, false); err != nil {
		fail("gagal menambah biner:", err)
	}
	if err := zw.Close(); err != nil {
		fail("gagal menutup zip:", err)
	}
	fmt.Println("selesai:", m.Zip())
}
