#!/system/bin/sh
# Menghapus data module saat module dicopot. Hapus file ini bila data harus tetap ada.
ID=$(sed -n 's/^id=//p' ${0%/*}/module.prop)
[ -n "$ID" ] && rm -rf /data/adb/$ID
