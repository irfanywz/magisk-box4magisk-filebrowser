#!/system/bin/sh
# Tombol "Action" di Magisk: pastikan daemon hidup lalu buka panel.
MODDIR=${0%/*}
sh $MODDIR/ctl.sh start || exit 1
ID=$(sed -n 's/^id=//p' $MODDIR/module.prop)
. /data/adb/$ID/app.conf
sleep 1
am start -a android.intent.action.VIEW -d "http://127.0.0.1:$PORT/#pw=$(cat /data/adb/$ID/password)" >/dev/null
