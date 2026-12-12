VERSION ?= $(shell git describe --tags --abbrev=8 --dirty --always 2>/dev/null || printf unknown)
BUILD_DIR ?= build
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
XDG_DATA_HOME ?= $(HOME)/.local/share
USER_UNIT_DIR ?= $(XDG_DATA_HOME)/systemd/user

.PHONY: all daemon gsus install enable disable clean

all: daemon gsus

daemon:
	$(MAKE) -C src/daemon build VERSION="$(VERSION)" OUTPUT_DIR="$(abspath $(BUILD_DIR))"

gsus:
	$(MAKE) -C src/client build VERSION="$(VERSION)" OUTPUT_DIR="$(abspath $(BUILD_DIR))"

install: all
	install -d "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(USER_UNIT_DIR)"
	install -m 755 "$(BUILD_DIR)/gsusd" "$(DESTDIR)$(BINDIR)/gsusd"
	install -m 755 "$(BUILD_DIR)/gsus" "$(DESTDIR)$(BINDIR)/gsus"
	sed 's|@GSUSD_PATH@|$(BINDIR)/gsusd|g' src/daemon/gsus.service.in > "$(DESTDIR)$(USER_UNIT_DIR)/gsus.service"
	@printf 'Installed gsus. Run make enable to start the daemon now and at login.\n'

enable:
	systemctl --user daemon-reload
	systemctl --user enable gsus.service
	systemctl --user restart gsus.service

disable:
	systemctl --user disable --now gsus.service

clean:
	$(MAKE) -C src/daemon clean OUTPUT_DIR="$(abspath $(BUILD_DIR))"
	$(MAKE) -C src/client clean OUTPUT_DIR="$(abspath $(BUILD_DIR))"
