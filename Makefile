VERSION := $(shell cat VERSION)
LDFLAGS := -s -w -X main.version=$(VERSION)
GO      ?= go
DIST    := dist
DEBROOT := $(DIST)/deb/lg-monitor-switch_$(VERSION)_amd64

.PHONY: all linux windows deb test icons clean

all: deb windows

test:
	$(GO) vet ./...
	GOOS=windows $(GO) vet ./...
	$(GO) test ./...

icons:
	python3 scripts/make_icons.py

linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/lg-monitor-switch .

# Ícone e metadados de versão embutidos no .exe (gera rsrc_windows_amd64.syso).
rsrc_windows_amd64.syso: assets/icon.png VERSION Makefile
	$(GO) run github.com/tc-hib/go-winres@v0.3.3 simply \
		--arch amd64 --icon assets/icon.png --manifest gui \
		--product-name "LG Monitor Switch" --file-description "LG Monitor Switch" \
		--product-version $(VERSION) --file-version $(VERSION)

windows: rsrc_windows_amd64.syso
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS) -H windowsgui" \
		-o $(DIST)/lg-monitor-switch-$(VERSION)-setup.exe .

deb: linux
	rm -rf $(DEBROOT)
	install -Dm755 $(DIST)/lg-monitor-switch                       $(DEBROOT)/usr/bin/lg-monitor-switch
	install -Dm644 packaging/linux/lg-monitor-switch.desktop       $(DEBROOT)/usr/share/applications/lg-monitor-switch.desktop
	install -Dm644 packaging/linux/lg-monitor-switch.desktop       $(DEBROOT)/etc/xdg/autostart/lg-monitor-switch.desktop
	install -Dm644 assets/icon.png                              $(DEBROOT)/usr/share/icons/hicolor/256x256/apps/lg-monitor-switch.png
	install -Dm644 packaging/linux/60-lg-monitor-switch-i2c.rules $(DEBROOT)/usr/lib/udev/rules.d/60-lg-monitor-switch-i2c.rules
	install -d $(DEBROOT)/usr/lib/modules-load.d
	echo i2c-dev > $(DEBROOT)/usr/lib/modules-load.d/lg-monitor-switch.conf && chmod 644 $(DEBROOT)/usr/lib/modules-load.d/lg-monitor-switch.conf
	install -d $(DEBROOT)/DEBIAN
	sed 's/@VERSION@/$(VERSION)/' packaging/linux/control > $(DEBROOT)/DEBIAN/control
	install -m755 packaging/linux/postinst packaging/linux/postrm $(DEBROOT)/DEBIAN/
	dpkg-deb --root-owner-group --build $(DEBROOT) $(DIST)/lg-monitor-switch_$(VERSION)_amd64.deb

clean:
	rm -rf $(DIST) rsrc_windows_*.syso
