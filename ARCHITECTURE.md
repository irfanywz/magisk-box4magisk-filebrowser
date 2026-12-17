# Arsitektur

| Cari | File |
|---|---|
| Start, flag, folder box | `main.go` |
| Route API | `api.go` |
| Password | `auth.go` |
| Operasi file dan pengurungan path | `files.go` |
| Start/stop/restart box4root | `box.go` |
| UI | `web/index.html` |
| Module Magisk | `deploy/magisk/` |
| Build dan pasang | `tools/` |

Semua `/api/*` wajib header `X-Pin`. File hanya boleh di dalam `/data/adb/box`; symlink tidak dibuka.
Data module: `/data/adb/box_editor/` (`app.conf`, `password`, log).
