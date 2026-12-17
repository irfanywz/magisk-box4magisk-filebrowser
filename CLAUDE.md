# Aturan untuk agent AI

Baca `README.md` dan `ARCHITECTURE.md` dulu. Bahasa UI, log, dan dokumen: Indonesia.

1. Go pustaka standar saja. Script: POSIX sh, LF, lolos `sh -n`.
2. Setiap perubahan: tulis di `CHANGELOG.md`, naikkan `version` dan `versionCode` di `module.prop`.
3. Identitas module hanya di `module.prop`; jangan hardcode di tempat lain.
4. Zip hanya dibuat `tools/pack`. Jangan setel `GOOS`/`GOARCH` permanen di PC.
5. Cek sebelum selesai: `gofmt -l .`, `go vet ./...`, `go test ./...` (Linux/WSL), `GOOS=linux GOARCH=arm64 go build .`
6. Perubahan yang menyentuh iptables, ip, atau Magisk belum terbukti sebelum diuji di HP.
7. Jangan deploy atau reboot HP tanpa izin user.
