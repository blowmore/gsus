VERSION ?= development
OUTPUT_DIR ?= ../../build
CXX ?= c++
PKG_CONFIG ?= pkg-config
SDBUSCPP_VERSION := $(shell $(PKG_CONFIG) --modversion sdbus-c++ 2>/dev/null)
SDBUSCPP_MAJOR := $(firstword $(subst ., ,$(SDBUSCPP_VERSION)))
SDBUSCPP_CFLAGS := $(shell $(PKG_CONFIG) --cflags sdbus-c++ 2>/dev/null)
SDBUSCPP_LIBS := $(shell $(PKG_CONFIG) --libs sdbus-c++ 2>/dev/null)

.PHONY: build clean

build:
	@if ! $(PKG_CONFIG) --atleast-version=1.1 sdbus-c++; then \
		echo "sdbus-c++ 1.1 or newer development files are required" >&2; \
		exit 1; \
	fi
	mkdir -p "$(OUTPUT_DIR)"
	$(CXX) -std=c++17 -O2 -Wall -Wextra -Wpedantic $(SDBUSCPP_CFLAGS) -DGSUS_VERSION='"$(VERSION)"' -DGSUS_SDBUSCPP_MAJOR=$(SDBUSCPP_MAJOR) -o "$(OUTPUT_DIR)/gsus" main.cpp $(SDBUSCPP_LIBS)

clean:
	$(RM) "$(OUTPUT_DIR)/gsus"
