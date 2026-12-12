PREFIX  ?= $(HOME)/.local
UNITDIR ?= $(HOME)/.config/systemd/user
DESTDIR ?=
BINDIR   = $(PREFIX)/bin
APPDIR   = $(PREFIX)/share/applications

VERSION ?= 0.1.0
# Only a version given on purpose (make build VERSION=1.2.3, or from the
# environment, as packages and the CI do) goes into the program; a build from a
# checkout says "dev" and never asks to update.
GO_LDFLAGS = -s -w $(if $(filter command line environment,$(origin VERSION)),-X github.com/diegobarreramilla/prod_panel/internal/version.Version=$(VERSION))

.PHONY: all build test demo install uninstall clean dist deb rpm appimage android-core android android-release android-notice

all: build

build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$(GO_LDFLAGS)" -o bin/prodpanel ./cmd/prodpanel
	cmake -S ui -B build/ui -DCMAKE_BUILD_TYPE=Release $(CMAKE_FLAGS)
	cmake --build build/ui --parallel

test:
	go vet ./...
	go test ./...
	cmake -S ui -B build/test -DPRODPANEL_TESTS=ON
	cmake --build build/test --parallel --target tst_backend tst_qml
	ctest --test-dir build/test --output-on-failure

# Muestra el panel con datos inventados, sin servicio ni cuenta.
demo: build
	bin/prodpanel demo > build/demo.json
	build/ui/prodpanel-ui --snapshot build/demo.json

install: build
	install -Dm755 bin/prodpanel $(DESTDIR)$(BINDIR)/prodpanel
	install -Dm755 build/ui/prodpanel-ui $(DESTDIR)$(BINDIR)/prodpanel-ui
	install -d $(DESTDIR)$(UNITDIR)
	for u in prodpanel prodpanel-ui; do \
	  sed 's|@BINDIR@|$(BINDIR)|' packaging/$$u.service.in > $(DESTDIR)$(UNITDIR)/$$u.service; done
	install -d $(DESTDIR)$(APPDIR)
	sed 's|@BINDIR@|$(BINDIR)|' packaging/prodpanel-settings.desktop.in > $(DESTDIR)$(APPDIR)/prodpanel-settings.desktop
	@echo "Para activarlo o actualizarlo: systemctl --user daemon-reload && systemctl --user enable prodpanel prodpanel-ui && systemctl --user restart prodpanel prodpanel-ui"

uninstall:
	-systemctl --user disable --now prodpanel-ui prodpanel
	rm -f $(BINDIR)/prodpanel $(BINDIR)/prodpanel-ui $(UNITDIR)/prodpanel.service $(UNITDIR)/prodpanel-ui.service $(APPDIR)/prodpanel-settings.desktop

# Source tarball with the Go modules, for builds without network (rpm, COPR).
dist:
	go mod vendor
	mkdir -p build
	{ git ls-files --cached --others --exclude-standard; find vendor -type f; } | tar --transform 's|^|prodpanel-$(VERSION)/|' -czf build/prodpanel-$(VERSION).tar.gz -T -
	rm -rf ./vendor

# Packages, each built in a container of its distribution.
deb:
	for d in debian:13 ubuntu:26.04; do docker run --rm -v $(CURDIR):/src -w /src -e VERSION=$(VERSION) $$d packaging/linux/deb.sh; done
rpm:
	docker run --rm -v $(CURDIR):/src -w /src fedora:43 packaging/linux/rpm.sh
appimage:
	docker run --rm -v $(CURDIR):/src -w /src ubuntu:24.04 packaging/linux/appimage.sh

# The Android app: the Go core as a shared library (android-core), then the
# Qt app around it (android). Only arm64-v8a: on x86_64 the SQLite driver uses
# lstat, which Android forbids to apps; the x86_64 emulator runs arm64 apps.
ANDROID_SDK ?= $(HOME)/Android/Sdk
ANDROID_NDK ?= $(lastword $(sort $(wildcard $(ANDROID_SDK)/ndk/*)))
ANDROID_API ?= 28
QT_ANDROID  ?= $(lastword $(sort $(wildcard $(HOME)/Qt/6.*/android_arm64_v8a)))
# The desktop Qt of the same version, whose tools the Android build runs.
QT_HOST     ?= /usr
# x.y.z; Play takes the version code from it (1.2.3 is 10203), so raise it
# for every upload.
ANDROID_VERSION ?= 0.1.0
ANDROID_CMAKE = $(QT_ANDROID)/bin/qt-cmake -S ui -B build/mobile -DCMAKE_BUILD_TYPE=Release -DQT_HOST_PATH=$(QT_HOST) \
	  -DANDROID_SDK_ROOT=$(ANDROID_SDK) -DANDROID_NDK_ROOT=$(ANDROID_NDK) \
	  -DPRODPANEL_ANDROID_VERSION=$(ANDROID_VERSION)
android-core:
	CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
	  CC=$(ANDROID_NDK)/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android$(ANDROID_API)-clang \
	  go build -trimpath -buildvcs=false -ldflags="-s -w -extldflags=-Wl,-soname,libprodcore.so" \
	  -buildmode=c-shared -o build/android/arm64-v8a/libprodcore.so ./cmd/prodcore
android: android-core
	$(ANDROID_CMAKE) -DQT_ANDROID_SIGN_AAB=OFF
	cmake --build build/mobile --parallel --target apk
	scripts/android-check.py build/mobile/android-build
	@echo "APK sin firmar: build/mobile/android-build/prodpanel-mobile.apk"
# The bundle for Google Play, signed with the upload key (docs/PUBLICAR_ANDROID.md):
#   QT_ANDROID_KEYSTORE_PATH, QT_ANDROID_KEYSTORE_ALIAS,
#   QT_ANDROID_KEYSTORE_STORE_PASS, QT_ANDROID_KEYSTORE_KEY_PASS
android-release: android-core
	@test -n "$$QT_ANDROID_KEYSTORE_PATH" -a -n "$$QT_ANDROID_KEYSTORE_ALIAS" || \
	  { echo "Falta la clave de subida: QT_ANDROID_KEYSTORE_PATH y QT_ANDROID_KEYSTORE_ALIAS (ver docs/PUBLICAR_ANDROID.md)"; exit 1; }
	$(ANDROID_CMAKE) -DQT_ANDROID_SIGN_AAB=ON
	cmake --build build/mobile --parallel --target aab
	scripts/android-check.py build/mobile/android-build
	@echo "Para Google Play: build/mobile/android-build/build/outputs/bundle/release/android-build-release.aab"
# The licenses the app shows in Settings → About; after changing Go modules or Qt.
android-notice:
	scripts/android-notice.sh

clean:
	rm -rf bin build
