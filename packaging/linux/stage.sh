#!/bin/sh
# Lays out an installation in $1 with prefix $2 (default /usr), from bin/ and
# build/ui/. Used by the .deb, the .rpm and the AppImage.
#   NO_LICENSE=1    the package system installs the license itself
#   NO_AUTOSTART=1  no entry for every user (the AppImage offers its own)
set -eu
dest=$1 prefix=${2:-/usr}
here=$(dirname "$0")
install -Dm755 bin/prodpanel "$dest$prefix/bin/prodpanel"
install -Dm755 build/ui/prodpanel-ui "$dest$prefix/bin/prodpanel-ui"
install -Dm644 "$here/prodpanel.desktop" "$dest$prefix/share/applications/prodpanel.desktop"
install -Dm644 "$here/prodpanel.png" "$dest$prefix/share/icons/hicolor/256x256/apps/prodpanel.png"
[ -n "${NO_LICENSE:-}" ] || install -Dm644 LICENSE "$dest$prefix/share/licenses/prodpanel/LICENSE"
# Every user gets it at login; "Open when I sign in" in the settings opts out.
[ -n "${NO_AUTOSTART:-}" ] || install -Dm644 "$here/prodpanel-autostart.desktop" "$dest/etc/xdg/autostart/prodpanel.desktop"
