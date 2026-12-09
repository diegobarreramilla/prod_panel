PREFIX  ?= $(HOME)/.local
UNITDIR ?= $(HOME)/.config/systemd/user
DESTDIR ?=
BINDIR   = $(PREFIX)/bin

.PHONY: all build test demo install uninstall clean

all: build

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/prodpanel ./cmd/prodpanel
	cmake -S ui -B build/ui -DCMAKE_BUILD_TYPE=Release
	cmake --build build/ui --parallel

test:
	go vet ./...
	go test ./...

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
	@echo "Para activarlo: systemctl --user daemon-reload && systemctl --user enable --now prodpanel prodpanel-ui"

uninstall:
	-systemctl --user disable --now prodpanel-ui prodpanel
	rm -f $(BINDIR)/prodpanel $(BINDIR)/prodpanel-ui $(UNITDIR)/prodpanel.service $(UNITDIR)/prodpanel-ui.service

clean:
	rm -rf bin build
