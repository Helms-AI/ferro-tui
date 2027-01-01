FERRO_BIN ?= ferro
ARCHITECT ?= ferro-architect
HOST := hosts/terminal
MANIFEST := $(HOST)/internal/hostspec/workspace.json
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
	cd $(HOST) && FERRO_TUI_CAPACITY=1 go test -count=1 -v ./internal/studio -run '^TestModCapacity$$'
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

# The shared workflow calls this target: pull requests on Linux x64, pushes on macOS arm64.
CI_PLATFORM := $(shell uname -s)-$(shell uname -m)
CI_GO_Darwin-arm64 := go1.27.5.darwin-arm64.tar.gz
CI_SHA_Darwin-arm64 := fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0
CI_GO_Linux-x86_64 := go1.27.5.linux-amd64.tar.gz
CI_SHA_Linux-x86_64 := 174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
CI_GO := $(CI_GO_$(CI_PLATFORM))
CI_SHA := $(CI_SHA_$(CI_PLATFORM))
.PHONY: ci
ci:
	test -n "$(CI_GO)"
	mkdir -p target
	curl -fsSL --retry 3 "https://go.dev/dl/$(CI_GO)" -o target/$(CI_GO)
	cd target && printf '%s  %s\n' "$(CI_SHA)" "$(CI_GO)" | shasum -a 256 -c -
	tar -xzf target/$(CI_GO) -C target
	PATH="$(CURDIR)/target/go/bin:$$PATH" $(MAKE) verify-host build
	cd $(HOST) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 "$(CURDIR)/target/go/bin/go" vet ./...
