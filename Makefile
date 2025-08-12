APP=iso-sokoban
BIN_DIR=bin
MAIN=./cmd/game

.PHONY: run build test fmt clean deps

run:
	go run $(MAIN)

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP) $(MAIN)

test:
	go test ./internal/game

fmt:
	go fmt ./...

clean:
	rm -rf $(BIN_DIR)

deps:
	@echo "Use scripts/setup_unix.sh or scripts/setup_windows.ps1 for system deps."
	go mod tidy
