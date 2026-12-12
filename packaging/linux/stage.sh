#!/bin/sh
# Lays out an installation in $1 with prefix $2 (default /usr), from bin/ and
# build/ui/. Used by the .deb, the .rpm and the AppImage.
#   NO_LICENSE=1    the package system installs the license itself
#   NO_AUTOSTART=1  no entry for every user (the AppImage offers its own)
#   NO_UFW=1, NO_FIREWALLD=1  without that firewall's description of the port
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
# The phone's port, by name in the firewalls' tools ("ufw allow ProdPanel",
# firewalld's "prodpanel" service). Neither opens it: the settings do, asking.
[ -n "${NO_UFW:-}" ] || install -Dm644 "$here/prodpanel.ufw" "$dest/etc/ufw/applications.d/prodpanel"
[ -n "${NO_FIREWALLD:-}" ] || install -Dm644 "$here/prodpanel-firewalld.xml" "$dest$prefix/lib/firewalld/services/prodpanel.xml"
