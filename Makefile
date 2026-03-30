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

.PHONY: all clean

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
