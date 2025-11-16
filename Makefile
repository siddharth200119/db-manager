BINARY_NAME=db-manager
VERSION=0.1.0
BUILD_DIR=build

.PHONY: build build-all test test-integration clean install docker-up docker-down

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/db-manager/main.go

build-all:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 cmd/db-manager/main.go
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 cmd/db-manager/main.go
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/db-manager/main.go
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/db-manager/main.go
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/db-manager/main.go
	GOOS=windows GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-arm64.exe cmd/db-manager/main.go

test:
	go test -v -cover ./...

test-integration: docker-up
	sleep 5
	go test -v -tags=integration ./test/...
	$(MAKE) docker-down

docker-up:
	cd test && docker-compose up -d

docker-down:
	cd test && docker-compose down -v

clean:
	rm -rf $(BUILD_DIR)

install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/

