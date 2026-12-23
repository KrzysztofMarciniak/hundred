GOROOT := $(shell go env GOROOT)
WASM_EXEC := $(firstword $(wildcard $(GOROOT)/lib/wasm/wasm_exec.js $(GOROOT)/misc/wasm/wasm_exec.js))

.PHONY: build serve test clean

build:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/app.wasm .
	test -f nerd.ttf || curl -fsSL -o nerd.ttf https://raw.githubusercontent.com/ryanoasis/nerd-fonts/v3.2.1/patched-fonts/NerdFontsSymbolsOnly/SymbolsNerdFontMono-Regular.ttf
	cp nerd.ttf web/index.html "$(WASM_EXEC)" dist/

serve: build
	go run ./cmd/serve

test:
	go test ./core

clean:
	rm -rf dist
