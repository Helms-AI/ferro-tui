FERRO_BIN ?= ferro
ARCHITECT ?= ferro-architect
HOST := hosts/terminal
MANIFEST := $(HOST)/internal/studio/workspace.json
THEME := d5f92898998c28cfa40eaa7020edd2e9dcb1ad70
BIN_DIR ?= $(HOME)/.local/bin
VERSION := $(shell cat VERSION)

.PHONY: build test check verify-host generate core install release
build:
	mkdir -p target
	cd $(HOST) && go build -trimpath -ldflags="-s -w" -o ../../target/ferro-tui .

test:
	cd $(HOST) && go vet ./... && go test -race ./...

core:
	test "$$(git -C ../ferro-theme rev-parse HEAD)" = "$(THEME)"
	mkdir -p target
	"$(FERRO_BIN)" build . -o target/manifest
	target/manifest > target/manifest.json

generate: core
	cp target/manifest.json $(MANIFEST)

verify-host: core test
	cmp $(MANIFEST) target/manifest.json
	test -z "$$(cd $(HOST) && gofmt -l .)"

check: verify-host
	"$(FERRO_BIN)" check --json .
	"$(FERRO_BIN)" test .
	"$(ARCHITECT)" audit-atomic --json .

install: build
	target/ferro-tui setup
	mkdir -p "$(BIN_DIR)"
	install -m 755 target/ferro-tui "$(BIN_DIR)/ferro-tui"

release: check
	mkdir -p target/v$(VERSION)
	cd $(HOST) && for platform in darwin-arm64 linux-arm64 linux-amd64; do \
	  CGO_ENABLED=0 GOOS=$${platform%-*} GOARCH=$${platform#*-} go build -trimpath -ldflags="-s -w" -o ../../target/v$(VERSION)/ferro-tui-$$platform . || exit 1; \
	done
	cd target/v$(VERSION) && shasum -a 256 ferro-tui-* > SHA256SUMS.txt
