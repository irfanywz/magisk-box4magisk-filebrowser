ID=$(sed -n 's/^id=//p' $MODPATH/module.prop)
[ "$ARCH" = arm64 ] || abort "! Hanya mendukung arm64"
set_perm_recursive $MODPATH 0 0 0755 0644
set_perm $MODPATH/bin/$ID 0 0 0755
for f in ctl.sh service.sh action.sh; do set_perm $MODPATH/$f 0 0 0755; done
