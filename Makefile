# Version is derived from git tags, falling back to a short commit hash.
# Override on the command line: make build VERSION=1.2.3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: build version

# Build the trello binary into dist/ with the version injected,
# then expose the short `tl` alias as a symlink next to it.
build:
	go build -ldflags "$(LDFLAGS)" -o dist/trello ./cmd/trello
	ln -sf trello dist/tl

# Print the version that would be injected.
version:
	@echo $(VERSION)
