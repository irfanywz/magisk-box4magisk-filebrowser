# Box Editor

![preview.png](preview.png)

Module Magisk: editor file config box4root (`/data/adb/box`) lewat web. Dibuat dari starter-magisk-go.

## Pasang
`go run ./tools/deploy -reboot`, atau `go run ./tools/pack` lalu pasang zip dari `dist/` lewat Magisk.

## Pakai
- Bookmark: buka folder atau file lalu simpan alamatnya, mis. `#/clash/config.yaml`.
- Kalau web tidak terbuka: `su -c "sh /data/adb/modules/box_editor/ctl.sh diag"`.
- Di HP: tombol **Action** module di Magisk (password terisi otomatis).
- Dari PC: `http://<ip-hp>:9091`, password default `admin`.
- Ganti password: ubah isi `/data/adb/box_editor/password`, lalu `ctl.sh restart`.
- Setiap simpan membuat cadangan `<file>.bak`. Upload maksimal 64 MB.

Koneksi memakai HTTP biasa: password dan isi file tidak terenkripsi. Pakai hanya di hotspot/Wi-Fi sendiri.
