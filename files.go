// Operasi file, dikurung di folder root.
package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Files struct{ root string }

type Entry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
	Size int64  `json:"size"`
}

var errOutside = errors.New("di luar folder box")

// resolve mengubah path relatif jadi path asli. Folder induk (setelah symlink diikuti) harus di dalam root.
func (f Files) resolve(rel string) (string, error) {
	root, err := filepath.EvalSymlinks(f.root)
	if err != nil {
		return "", err
	}
	clean := path.Clean("/" + rel)
	if clean == "/" {
		return root, nil
	}
	full := filepath.Join(root, filepath.FromSlash(clean))
	parent, err := filepath.EvalSymlinks(filepath.Dir(full))
	if err != nil {
		return "", err
	}
	if parent != root && !strings.HasPrefix(parent, root+string(os.PathSeparator)) {
		return "", errOutside
	}
	return filepath.Join(parent, filepath.Base(full)), nil
}

// target seperti resolve, tapi menolak symlink (supaya baca/tulis tidak keluar root).
func (f Files) target(rel string) (string, error) {
	p, err := f.resolve(rel)
	if err != nil {
		return "", err
	}
	if st, err := os.Lstat(p); err == nil && st.Mode()&fs.ModeSymlink != 0 {
		return "", errors.New("symlink tidak bisa dibuka")
	}
	return p, nil
}

func (f Files) List(rel string) ([]Entry, error) {
	p, err := f.resolve(rel)
	if err != nil {
		return nil, err
	}
	items, err := os.ReadDir(p)
	if err != nil {
		return nil, err
	}
	out := []Entry{}
	for _, it := range items {
		info, err := it.Info()
		if err != nil {
			continue
		}
		out = append(out, Entry{it.Name(), it.IsDir(), info.Size()})
	}
	return out, nil
}

func (f Files) Open(rel string) (*os.File, error) {
	p, err := f.target(rel)
	if err != nil {
		return nil, err
	}
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("bukan file biasa")
	}
	return os.Open(p)
}

// Save menyimpan isi baru. File lama dicadangkan ke .bak; izin dan pemilik file tidak berubah.
func (f Files) Save(rel string, r io.Reader) error {
	p, err := f.target(rel)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(r) // baca penuh dulu supaya file tidak terpotong bila koneksi putus
	if err != nil {
		return err
	}
	if st, err := os.Stat(p); err == nil && !strings.HasSuffix(p, ".bak") {
		old, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		bak, err := f.target(rel + ".bak")
		if err != nil {
			return err
		}
		if err := os.WriteFile(bak, old, st.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.WriteFile(p, data, 0o644)
}

func (f Files) Op(op, rel, to string) error {
	p, err := f.resolve(rel)
	if err != nil {
		return err
	}
	root, _ := f.resolve("")
	if p == root {
		return errors.New("folder utama tidak boleh diubah")
	}
	switch op {
	case "mkdir":
		return os.Mkdir(p, 0o755)
	case "delete":
		return os.RemoveAll(p)
	case "rename":
		q, err := f.resolve(to)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(q); err == nil {
			return errors.New("nama tujuan sudah ada")
		}
		return os.Rename(p, q)
	}
	return errors.New("operasi tidak dikenal")
}
