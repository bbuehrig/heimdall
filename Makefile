# Heimdall — LOCAL DOCUMENT INTELLIGENCE
# Prefer Dagger for release builds:
#   dagger call check --version=0.1.0 export --path=./dist

BINARY := heimdall
BUILD_DIR := build
MAIN := ./cmd/heimdall
VERSION ?= $(shell grep -E '^\s*var Version' internal/version/version.go | sed -E 's/.*"([^"]+)".*/\1/')
LDFLAGS := -s -w -X heimdall/internal/version.Version=$(VERSION)

.PHONY: build
build:
	@mkdir -p $(BUILD_DIR)
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(MAIN)

OS_ARCHES := \
	windows-amd64 \
	windows-arm64 \
	linux-amd64 \
	linux-arm64 \
	darwin-amd64 \
	darwin-arm64

.PHONY: build-all $(OS_ARCHES)
build-all: $(OS_ARCHES)

define build_target
$(1):
	@mkdir -p $(BUILD_DIR)
	GOOS=$(word 1,$(subst -, ,$(1))) GOARCH=$(word 2,$(subst -, ,$(1))) go build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY)-$(1)$(if $(filter windows-%,$(1)),.exe,) $(MAIN)
	@echo "Built $(BUILD_DIR)/$(BINARY)-$(1)$(if $(filter windows-%,$(1)),.exe,)"
endef

$(foreach t,$(OS_ARCHES),$(eval $(call build_target,$(t))))

.PHONY: test
test:
	go test ./...

.PHONY: dagger-test dagger-build dagger-check
dagger-test:
	dagger call test

dagger-build:
	dagger call build --version=$(VERSION) export --path=./dist

dagger-check:
	dagger call check --version=$(VERSION) export --path=./dist

.PHONY: docker
docker:
	docker build --build-arg VERSION=$(VERSION) -t heimdall:$(VERSION) .

.PHONY: clean
clean:
	rm -rf $(BUILD_DIR) dist bin
