BIN_NAME := codex-auth-tui
ALIAS_NAME := codauth
PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin

.PHONY: build install uninstall test run clean

build:
	go build -o bin/$(BIN_NAME) .

install:
	mkdir -p $(BINDIR)
	go build -o $(BINDIR)/$(BIN_NAME) .
	rm -f $(BINDIR)/$(ALIAS_NAME)
	ln -s $(BINDIR)/$(BIN_NAME) $(BINDIR)/$(ALIAS_NAME)
	-xattr -d com.apple.quarantine $(BINDIR)/$(BIN_NAME) 2>/dev/null
	-xattr -d com.apple.provenance $(BINDIR)/$(BIN_NAME) 2>/dev/null
	@echo "Installed $(BIN_NAME) and $(ALIAS_NAME) to $(BINDIR)"
	@echo "If needed, add this to your shell profile:"
	@echo "  export PATH=\"$(BINDIR):\$$PATH\""

uninstall:
	rm -f $(BINDIR)/$(BIN_NAME) $(BINDIR)/$(ALIAS_NAME)

test:
	go test ./...

run:
	go run .

clean:
	rm -rf bin .gocache .gomodcache .tmp-codex
