#!/system/bin/sh
export PATH=/system/bin:/system/xbin:$PATH
MODDIR=$(cd "${0%/*}" && pwd)
ID=$(sed -n 's/^id=//p' $MODDIR/module.prop)
B=$MODDIR/bin/$ID
D=/data/adb/$ID
CONF=$D/app.conf
mkdir -p $D
[ -f $CONF ] || printf 'BIND=0.0.0.0\nPORT=9091\nDNS=1.1.1.1:53\n' > $CONF
# Migrasi port bawaan lama (conf yang sudah ada tidak ditulis ulang).
sed -i 's/^PORT=55581$/PORT=9091/' $CONF
. $CONF

running() {
  P=$(cat $D/app.pid 2>/dev/null)
  [ -n "$P" ] && grep -q "$ID" /proc/$P/cmdline 2>/dev/null
}

# Bila BIND bukan loopback, port wajib ditutup dari jaringan seluler.
firewall() {
  [ "$BIND" = 127.0.0.1 ] && return 0
  for T in iptables ip6tables; do
    for IF in rmnet+ ccmni+; do
      $T -w 30 -C INPUT -i $IF -p tcp --dport $PORT -j DROP 2>/dev/null ||
        $T -w 30 -I INPUT -i $IF -p tcp --dport $PORT -j DROP || return 1
    done
  done
}

start() {
  running && { echo "sudah berjalan"; return 0; }
  firewall || { echo "firewall gagal, daemon tidak dijalankan"; return 1; }
  nohup sh -c "while true; do $B -data $D -bind $BIND -port $PORT -dns $DNS; rc=\$?; [ \$rc -eq 0 ] && break; [ \$rc -eq 3 ] || sleep 10; done" >/dev/null 2>$D/app.err </dev/null &
  sleep 2
  running && { echo "dijalankan: http://127.0.0.1:$PORT"; return 0; }
  echo "GAGAL jalan:"; tail -n 5 $D/app.log $D/app.err 2>/dev/null; return 1
}

stop() {
  running || { echo "tidak berjalan"; return 0; }
  kill $P
  i=0; while running && [ $i -lt 10 ]; do sleep 1; i=$((i+1)); done
  echo "berhenti"
}

case "$1" in
  start) start;;
  stop) stop;;
  restart) stop; sleep 1; start;;
  status) if running; then echo "RUNNING pid=$P http://127.0.0.1:$PORT"; else echo "MATI"; fi;;
  diag) $0 status; cat $CONF; echo "== log"; tail -n 15 $D/app.log $D/app.err $D/boot.log 2>/dev/null
        echo "== port"; netstat -ltnp 2>/dev/null | grep ":$PORT ";;
  log) tail -n ${2:-30} $D/app.log;;
  logerr) tail -n ${2:-30} $D/app.err;;
  autostart) rm -f $D/disable_autostart; echo "autostart ON";;
  noautostart) touch $D/disable_autostart; echo "autostart OFF";;
  *) echo "pakai: ctl.sh start|stop|restart|status|diag|log [N]|logerr [N]|autostart|noautostart";;
esac
