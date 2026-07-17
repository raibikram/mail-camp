BIN_NAME=email-camp
CMD_PATH=./cmd/email-camp
SWAG_ENTRY=$(CMD_PATH)/main.go
DOCS_DIR=docs

.PHONY: run build swag tidy clean

## run: Start the development server
run:
	go run $(CMD_PATH)/main.go

## build: Compile the binary
build:
	go build -o bin/$(BIN_NAME) $(CMD_PATH)

## swag: Regenerate Swagger documentation
swag:
	swag init -g $(SWAG_ENTRY) --output $(DOCS_DIR)

## tidy: Tidy go modules
tidy:
	go mod tidy

## clean: Remove compiled binaries
clean:
	rm -rf bin/

## help: Show this help
help:
	@grep -E '^##' Makefile | sed 's/## //'
