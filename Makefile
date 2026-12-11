PREFIX  ?= $(HOME)/.local
UNITDIR ?= $(HOME)/.config/systemd/user
DESTDIR ?=
BINDIR   = $(PREFIX)/bin
APPDIR   = $(PREFIX)/share/applications

VERSION ?= 0.1.0

.PHONY: all build test demo install uninstall clean dist deb rpm appimage android-core android

all: build

build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o bin/prodpanel ./cmd/prodpanel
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
android-core:
	CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
	  CC=$(ANDROID_NDK)/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android$(ANDROID_API)-clang \
	  go build -trimpath -buildvcs=false -ldflags="-s -w -extldflags=-Wl,-soname,libprodcore.so" \
	  -buildmode=c-shared -o build/android/arm64-v8a/libprodcore.so ./cmd/prodcore
android: android-core
	$(QT_ANDROID)/bin/qt-cmake -S ui -B build/mobile -DCMAKE_BUILD_TYPE=Release -DQT_HOST_PATH=/usr \
	  -DANDROID_SDK_ROOT=$(ANDROID_SDK) -DANDROID_NDK_ROOT=$(ANDROID_NDK)
	cmake --build build/mobile --parallel --target apk
	@echo "APK sin firmar: build/mobile/android-build/prodpanel-mobile.apk"

clean:
	rm -rf bin build
