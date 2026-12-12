VERSION ?= development
OUTPUT_DIR ?= ../../build
CONTRACT_SOURCE := ../shared/org.gsus.xml
CONTRACT_BASE64 := $(shell base64 -w 0 "$(CONTRACT_SOURCE)")

.PHONY: build clean

build:
	mkdir -p "$(OUTPUT_DIR)"
	@go build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.dbusContractBase64=$(CONTRACT_BASE64)" -o "$(OUTPUT_DIR)/gsusd" ./cmd/gsusd

clean:
	$(RM) "$(OUTPUT_DIR)/gsusd"
