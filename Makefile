.DEFAULT_GOAL := help
.PHONY: help build install install-project uninstall uninstall-project update logs test test-integration lint clean

PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin
LOG_FILE ?= $(HOME)/.local/state/ala/ala.log

help:
	@echo "ALA - available make commands:"
	@echo ""
	@echo "  make build              Compile the ala program into ./bin/ala"
	@echo "  make install            Install ala + create the /ala skill in ~/.claude (all projects)"
	@echo "  make install-project    Install ala + create the /ala skill in ./.claude (this project only)"
	@echo "  make uninstall          Remove the installed ala program and the ~/.claude /ala skill"
	@echo "  make uninstall-project  Remove the ./.claude /ala skill and Stop hook (keeps the CLI)"
	@echo "  make update             Pull latest source and update existing ala installs"
	@echo "  make logs               Show the latest ala log entries"
	@echo "  make test               Run the fast unit tests (no Ollama required)"
	@echo "  make test-integration   Run the integration tests; needs a local Ollama with qwen2.5:7b"
	@echo "  make lint               Run golangci-lint, if it is installed"
	@echo "  make clean              Delete build artifacts (the ./bin folder)"
	@echo "  make help               Show this message"

build:
	go build -o bin/ala ./cmd/ala

install: build
	mkdir -p $(BINDIR)
	cp bin/ala $(BINDIR)/ala
	@echo "Installed the ala program to $(BINDIR)/ala"
	$(BINDIR)/ala install

install-project: build
	mkdir -p $(BINDIR)
	cp bin/ala $(BINDIR)/ala
	@echo "Installed the ala program to $(BINDIR)/ala"
	$(BINDIR)/ala install --project

uninstall:
	-$(BINDIR)/ala uninstall
	rm -f $(BINDIR)/ala
	@echo "Removed $(BINDIR)/ala"

uninstall-project:
	$(BINDIR)/ala uninstall --project

update:
	git pull
	$(MAKE) build
	mkdir -p $(BINDIR)
	cp bin/ala $(BINDIR)/ala
	@echo "Installed the ala program to $(BINDIR)/ala"
	@if [ -f "$(HOME)/.claude/skills/ala/.ala_version" ]; then $(BINDIR)/ala install; else echo "Global /ala skill not installed; skipping"; fi
	@if [ -f ".claude/skills/ala/.ala_version" ]; then $(BINDIR)/ala install --project; else echo "Project /ala skill not installed; skipping"; fi
	@echo "Logs preserved at $(LOG_FILE)"

logs:
	@go run ./cmd/ala logs

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/
