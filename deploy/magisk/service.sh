#!/system/bin/sh
MODDIR=${0%/*}
ID=$(sed -n 's/^id=//p' $MODDIR/module.prop)
D=/data/adb/$ID
mkdir -p $D
until [ "$(getprop sys.boot_completed)" = 1 ]; do sleep 5; done
sleep 10
[ -f $D/disable_autostart ] && exit 0
sh $MODDIR/ctl.sh start >>$D/boot.log 2>&1
