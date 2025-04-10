APP_NAME := bumpx
BUILD_DIR := bin
BINARY := $(BUILD_DIR)/$(APP_NAME)
BRANCH := main

all: build commit push

build:
	@echo "🔨 Building $(APP_NAME)..."
	mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY) main.go

commit:
	@echo "📦 Committing binary to Git..."
	git add $(BINARY)
	git commit -m "build: update binary"

push:
	@echo "🚀 Pushing binary to origin..."
	git push origin $(BRANCH)