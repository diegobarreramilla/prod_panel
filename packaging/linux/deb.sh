#!/bin/sh
# Builds build/prodpanel_<version>_<distro>_amd64.deb. Run on the distribution it
# is for, from the repository, e.g. in a container:
#   docker run --rm -v $PWD:/src -w /src debian:13 packaging/linux/deb.sh
set -eu
# Given (a release), it also goes into the program; else it says "dev".
version=${VERSION:-0.1.0}
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends golang-go ca-certificates git cmake g++ make pkg-config dpkg-dev \
  qt6-base-dev qt6-base-private-dev qt6-declarative-dev qt6-wayland-dev liblayershellqtinterface-dev \
  libkf6windowsystem-dev libxcb1-dev >/dev/null
# The distribution's Go may be older than go.mod asks for: then Go fetches its own.
export GOTOOLCHAIN=auto
make build
root=$(mktemp -d) meta=$(mktemp -d)
packaging/linux/stage.sh "$root"
. /etc/os-release
# Libraries, as dpkg finds them; QML modules are loaded at run time, so by hand.
mkdir -p "$meta/debian" && printf 'Source: prodpanel\n' > "$meta/debian/control"
libs=$(cd "$meta" && dpkg-shlibdeps -O -e "$root/usr/bin/prodpanel-ui" 2>/dev/null | sed 's/^shlibs:Depends=//')
mkdir -p "$root/DEBIAN"
cat > "$root/DEBIAN/control" <<CONTROL
Package: prodpanel
Version: $version~$ID$VERSION_ID
Architecture: amd64
Maintainer: ProdPanel <noreply@github.com>
Depends: $libs, qml6-module-qtquick, qml6-module-qtquick-controls, qml6-module-qtquick-dialogs, qml6-module-qtquick-templates, qml6-module-qtquick-shapes, qml6-module-qtquick-window, qml6-module-qtqml-workerscript, qt6-wayland, git
Recommends: gnome-keyring | kwalletmanager, pkexec
Section: utils
Priority: optional
Homepage: https://github.com/diegobarreramilla/prod_panel
Description: Productivity panel for developers on the desktop
 Shows coding time and GitHub activity on the wallpaper.
CONTROL
# Files in /etc are the administrator's: an upgrade keeps their changes.
(cd "$root" && find etc -type f | sed 's|^|/|') > "$root/DEBIAN/conffiles"
mkdir -p build
dpkg-deb --root-owner-group --build "$root" "build/prodpanel_${version}_${ID}${VERSION_ID}_amd64.deb" >/dev/null
ls build/*.deb
