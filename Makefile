BINARY    := gitloglore
BUILD_DIR := build
CMD       := ./cmd/gitloglore

.PHONY: all build build-all test vet clean

all: build

## build: compile a binary for the current OS/arch into build/
build:
	@mkdir -p $(BUILD_DIR)
ifeq ($(OS),Windows_NT)
	go build -o $(BUILD_DIR)/$(BINARY) $(CMD)
	go build -o $(BUILD_DIR)/$(BINARY).exe $(CMD)
	@echo "built $(BUILD_DIR)/$(BINARY) and $(BUILD_DIR)/$(BINARY).exe"
else
	go build -o $(BUILD_DIR)/$(BINARY) $(CMD)
	@echo "built $(BUILD_DIR)/$(BINARY)"
endif

## build-all: cross-compile release binaries for macOS/Linux/Windows into build/
build-all:
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin  GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY)-darwin-arm64      $(CMD)
	GOOS=darwin  GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY)-darwin-amd64      $(CMD)
	GOOS=linux   GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY)-linux-amd64       $(CMD)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe $(CMD)
	@echo "built binaries in $(BUILD_DIR)/"

## test: run unit tests
test:
	go test ./test/...

## vet: run go vet
vet:
	go vet ./...

## clean: remove build artifacts
clean:
	rm -rf $(BUILD_DIR)
