package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// rotWriter: penulis log dengan rotasi berdasarkan ukuran. Saat file akan melewati max byte,
// file berjalan dipindah ke path.1, path.1 ke path.2, dan seterusnya sampai path.<keep> (yang tertua dihapus).
// Satu catatan log tidak pernah terpotong di tengah. keep=0 berarti file dikosongkan saja.
type rotWriter struct {
	mu   sync.Mutex
	path string
	max  int64
	keep int
	f    *os.File
	size int64
}

func newRotWriter(path string, max int64, keep int) (*rotWriter, error) {
	w := &rotWriter{path: path, max: max, keep: keep}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *rotWriter) open() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w.f, w.size = f, st.Size()
	return nil
}

func (w *rotWriter) rotate() {
	w.f.Close()
	w.f = nil
	if w.keep <= 0 {
		os.Remove(w.path)
	} else {
		for i := w.keep; i >= 1; i-- {
			src := w.path
			if i > 1 {
				src = fmt.Sprintf("%s.%d", w.path, i-1)
			}
			os.Rename(src, fmt.Sprintf("%s.%d", w.path, i)) // yang tidak ada diabaikan
		}
	}
}

func (w *rotWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f != nil && w.max > 0 && w.size > 0 && w.size+int64(len(p)) > w.max {
		w.rotate()
	}
	if w.f == nil {
		if err := w.open(); err != nil {
			return 0, err
		}
	}
	n, err := w.f.Write(p)
	w.size += int64(n)
	return n, err
}
