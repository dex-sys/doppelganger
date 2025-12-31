BINARY_NAME=doppelganger
BUILD_DIR=bin
CMD_PATH=cmd/doppelganger/main.go

.PHONY: all build clean test

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)
	@echo "Build successful! Binary is in $(BUILD_DIR)/$(BINARY_NAME)"

test:
	@echo "Running tests..."
	@go test -v ./tests/... ./internal/engine/... ./internal/requester/...

clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)
	@echo "Cleaned."
