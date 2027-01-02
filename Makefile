FERRO_BIN ?= ferro
HOST := hosts/terminal
MANIFEST := $(HOST)/internal/hostspec/workspace.json
THEME := d5f92898998c28cfa40eaa7020edd2e9dcb1ad70
BIN_DIR ?= $(HOME)/.local/bin

.PHONY: build test check verify-host generate core install program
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

install: build
	target/ferro-tui setup
	mkdir -p "$(BIN_DIR)"
	install -m 755 target/ferro-tui "$(BIN_DIR)/ferro-tui"

# ferro-kit calls this for each platform in ferro.product.json.
GO_TARGET_macos-arm64 := GOOS=darwin GOARCH=arm64
GO_TARGET_linux-aarch64 := GOOS=linux GOARCH=arm64
GO_TARGET_linux-x86_64 := GOOS=linux GOARCH=amd64
program:
	test -n "$(GO_TARGET_$(PLATFORM))" -a -n "$(OUT)"
	cd $(HOST) && CGO_ENABLED=0 $(GO_TARGET_$(PLATFORM)) go build -trimpath -ldflags="-s -w" -o "$(OUT)" .
