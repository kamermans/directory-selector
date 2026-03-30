APP     := dir-selector
VERSION := 1.0.2
LDFLAGS := -s -w -X main.version=$(VERSION)
DIST    := dist

PLATFORMS := \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: all clean github-release

all: $(PLATFORMS)

$(PLATFORMS):
	$(eval OS   := $(word 1,$(subst /, ,$@)))
	$(eval ARCH := $(word 2,$(subst /, ,$@)))
	$(eval EXT  := $(if $(filter windows,$(OS)),.exe,))
	$(eval OUT  := $(DIST)/$(APP)-$(OS)-$(ARCH)$(EXT))
	@echo "Building $(OUT)"
	@mkdir -p $(DIST)
	GOOS=$(OS) GOARCH=$(ARCH) CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(OUT) .
	upx -q $(OUT) || true

clean:
	rm -rf $(DIST)

github-release: all
	@if git ls-remote --tags origin | grep -q refs/tags/v$(VERSION); then \
		echo "ERROR: Release v$(VERSION) already exists — bump VERSION in Makefile"; \
		exit 1; \
	fi
	@BRANCH=$$(git rev-parse --abbrev-ref HEAD); \
	echo "This will create release v$(VERSION) on GitHub from branch '$$BRANCH'"; \
	read -p "Are you sure? (yes/no): " confirm; \
	if [ "$$(echo $$confirm | tr '[:upper:]' '[:lower:]')" != "yes" ]; then \
		echo "Aborted."; \
		exit 1; \
	fi; \
	gh release create --target "$$BRANCH" --generate-notes "v$(VERSION)" $(DIST)/*
