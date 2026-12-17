// Kontrol service box4root.
package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var boxMu sync.Mutex

var boxSteps = map[string][][2]string{
	"start":   {{"box.service", "start"}, {"box.iptables", "enable"}},
	"stop":    {{"box.iptables", "disable"}, {"box.service", "stop"}},
	"restart": {{"box.iptables", "disable"}, {"box.service", "restart"}, {"box.iptables", "enable"}},
	"status":  {{"box.service", "status"}},
}

// runBox menulis output ke file sementara: core yang jalan di background akan menahan pipe.
func runBox(root, action string) (string, error) {
	steps, ok := boxSteps[action]
	if !ok {
		return "", errors.New("aksi tidak dikenal")
	}
	boxMu.Lock()
	defer boxMu.Unlock()
	f, err := os.CreateTemp("", "box-*")
	if err != nil {
		if f, err = os.CreateTemp(root+"/run", "editor-*"); err != nil {
			return "", err
		}
	}
	defer os.Remove(f.Name())
	defer f.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	for _, s := range steps {
		c := exec.CommandContext(ctx, root+"/scripts/"+s[0], s[1])
		c.Stdout, c.Stderr = f, f
		if err = c.Run(); err != nil {
			break
		}
	}
	f.Seek(0, io.SeekStart)
	out, _ := io.ReadAll(io.LimitReader(f, 64<<10))
	return strings.TrimSpace(string(out)), err
}
