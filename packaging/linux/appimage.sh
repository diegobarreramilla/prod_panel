#!/bin/bash
# Builds build/ProdPanel-x86_64.AppImage with its own Qt, for distributions
# whose Qt is too old (e.g. Ubuntu 24.04). Build on the oldest system to
# support, because the result needs its C library or a newer one:
#   docker run --rm -v $PWD:/src -w /src ubuntu:24.04 packaging/linux/appimage.sh
set -euo pipefail
export LANG=C.UTF-8
QT=${QT:-6.8.3} LAYERSHELL=${LAYERSHELL:-v6.3.5} ECM=${ECM:-v6.13.0}
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends build-essential cmake ninja-build git curl ca-certificates file \
  python3-pip python3-venv golang-go pkg-config libgl1-mesa-dev libegl-dev libxkbcommon-dev libfontconfig1-dev \
  libwayland-dev wayland-protocols libxcb1-dev libxcb-cursor0 libxkbcommon-x11-0 libxcb-icccm4 libxcb-image0 \
  libglib2.0-0t64 libxcb-keysyms1 libxcb-randr0 libxcb-render-util0 libxcb-shape0 libxcb-xinerama0 libxcb-xkb1 libdbus-1-3 >/dev/null
work=$(mktemp -d)

# Qt, from the official builds.
python3 -m venv "$work/venv"
"$work/venv/bin/pip" -q install aqtinstall
"$work/venv/bin/aqt" install-qt -O "$work/qt" linux desktop "$QT" linux_gcc_64 >/dev/null
qt="$work/qt/$QT/gcc_64"

# layer-shell-qt, built against that Qt: it is not part of it.
git clone -q --depth 1 -b "$ECM" https://invent.kde.org/frameworks/extra-cmake-modules.git "$work/ecm"
cmake -S "$work/ecm" -B "$work/ecm/b" -G Ninja -DCMAKE_INSTALL_PREFIX="$work/kde" -DBUILD_TESTING=OFF
cmake --build "$work/ecm/b" --target install
git clone -q --depth 1 -b "$LAYERSHELL" https://invent.kde.org/plasma/layer-shell-qt.git "$work/lsq"
cmake -S "$work/lsq" -B "$work/lsq/b" -G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX="$work/kde" \
  -DCMAKE_PREFIX_PATH="$qt;$work/kde" -DBUILD_TESTING=OFF
cmake --build "$work/lsq/b" --target install

# ProdPanel. No KWindowSystem, so no blur here.
export GOTOOLCHAIN=auto
flags="-s -w"
[ -z "${VERSION:-}" ] || flags="$flags -X github.com/diegobarreramilla/prod_panel/internal/version.Version=$VERSION"
CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$flags" -o bin/prodpanel ./cmd/prodpanel
cmake -S ui -B build/appimage -G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_PREFIX_PATH="$qt;$work/kde"
cmake --build build/appimage
app="$work/AppDir"
mkdir -p build/ui && cp build/appimage/prodpanel-ui build/ui/prodpanel-ui
NO_LICENSE=1 NO_AUTOSTART=1 NO_UFW=1 NO_FIREWALLD=1 packaging/linux/stage.sh "$app"

# Bundle the libraries and plugins.
for t in linuxdeploy linuxdeploy-plugin-qt; do
  curl -fsSL -o "$work/$t" "https://github.com/linuxdeploy/$t/releases/download/continuous/$t-x86_64.AppImage"
  chmod +x "$work/$t"
done
export APPIMAGE_EXTRACT_AND_RUN=1 QMAKE="$qt/bin/qmake" PATH="$work:$PATH"
export LD_LIBRARY_PATH="$work/kde/lib/x86_64-linux-gnu:$work/kde/lib:$qt/lib"
export QML_SOURCES_PATHS="$PWD/ui/qml" EXTRA_PLATFORM_PLUGINS="libqwayland-generic.so;libqwayland-egl.so" EXTRA_QT_MODULES="waylandclient"
mkdir -p "$app/usr/plugins/wayland-shell-integration"
cp "$(find "$work/kde" -name liblayer-shell.so | head -1)" "$app/usr/plugins/wayland-shell-integration/"
cd build
OUTPUT=ProdPanel-x86_64.AppImage linuxdeploy --appdir "$app" -e "$app/usr/bin/prodpanel-ui" \
  -d "$app/usr/share/applications/prodpanel.desktop" -i "$app/usr/share/icons/hicolor/256x256/apps/prodpanel.png" \
  -l "$(find "$work/kde" -name 'libLayerShellQtInterface.so.6' | head -1)" --plugin qt --output appimage
ls -la ProdPanel-x86_64.AppImage
