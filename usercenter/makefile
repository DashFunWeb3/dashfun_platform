APP_NAME := usercenter
BUILD_DIR := build

GOOS := linux
GOARCH := amd64
CGO_ENABLED := 0

.PHONY: all build clean

all: build

build:
	@echo "🚀 Building $(APP_NAME) for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BUILD_DIR)/$(APP_NAME) .

clean:
	@echo "🧹 Cleaning up..."
	@rm -rf $(BUILD_DIR)