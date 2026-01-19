.PHONY: build install test clean

VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "0.1.0")
BINARY := claude-alerter
INSTALL_DIR ?= $(HOME)/.local/bin

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY) .

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY) $(INSTALL_DIR)/
	chmod +x $(INSTALL_DIR)/$(BINARY)

test:
	go test -v ./...

test-notification: build
	./$(BINARY) --test

clean:
	rm -f $(BINARY)
	go clean

# Development helpers
run:
	go run . --verbose

hook-config:
	go run . --hook-config

init-config:
	go run . --init

# Test with sample input
test-idle:
	@echo '{"hook_event_name":"Notification","notification_type":"idle_prompt","message":"Claude is waiting for input","cwd":"$(PWD)","session_id":"test-123"}' | go run . --verbose

test-permission:
	@echo '{"hook_event_name":"Notification","notification_type":"permission_prompt","message":"Claude needs permission to run: npm install","cwd":"$(PWD)","session_id":"test-123"}' | go run . --verbose

test-stop:
	@echo '{"hook_event_name":"Stop","cwd":"$(PWD)","session_id":"test-123"}' | go run . --verbose

# Cross-compilation
build-all:
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY)-darwin-arm64 .
	GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY)-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY)-windows-amd64.exe .
