#!/bin/sh
# Writes ui/mobile/NOTICE.txt: the licenses of everything the Android app
# ships (ProdPanel, Go and the modules its core links, Qt). The app shows it
# in Settings → About. Run it after changing Go dependencies or Qt:
#   make android-notice
set -eu
cd "$(dirname "$0")/.."
out=ui/mobile/NOTICE.txt

# The first file that exists.
first() {
	for f in "$@"; do
		if [ -f "$f" ]; then
			echo "$f"
			return
		fi
	done
	echo "falta uno de: $*" >&2
	exit 1
}
go_license=$(first "$(go env GOROOT)/LICENSE" /usr/share/licenses/go/LICENSE)
lgpl=$(first /usr/share/licenses/spdx/LGPL-3.0-only.txt /usr/share/common-licenses/LGPL-3)
gpl=$(first /usr/share/licenses/spdx/GPL-3.0-only.txt /usr/share/common-licenses/GPL-3)

section() {
	printf '\n\n==== %s ====\n\n' "$1"
	cat "$2"
}

{
	echo "ProdPanel para Android incluye software de terceros. Sus licencias siguen."
	echo "ProdPanel for Android includes third-party software. Their licenses follow."
	section "ProdPanel (MIT)" LICENSE
	section "Go" "$go_license"
	# The modules the phone core links, as the Android build compiles it.
	CGO_ENABLED=1 GOOS=android GOARCH=arm64 go list -deps \
		-f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/prodcore |
		sort -u | while read -r path version dir; do
			for f in LICENSE LICENSE.md LICENSE.txt COPYING; do
				if [ -f "$dir/$f" ]; then
					section "$path $version" "$dir/$f"
					break
				fi
			done
			for f in "$dir"/LICENSE-3RD-PARTY*; do # code they took from others
				if [ -f "$f" ]; then
					section "$path $version: $(basename "$f")" "$f"
				fi
			done
		done
	printf '\n\n==== Qt 6 (LGPL-3.0) ====\n\n'
	echo "Qt is used under the GNU Lesser General Public License v3. Its source code"
	echo "is at https://download.qt.io/official_releases/qt/ and ProdPanel's at"
	echo "https://github.com/diegobarreramilla/prod_panel, so the app can be rebuilt"
	echo "with a modified Qt. Qt's own third-party components and their licenses:"
	echo "https://doc.qt.io/qt-6/licenses-used-in-qt.html"
	section "GNU Lesser General Public License v3" "$lgpl"
	section "GNU General Public License v3" "$gpl"
} >"$out"
echo "$out: $(wc -c <"$out") bytes"
