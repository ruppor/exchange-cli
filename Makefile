BINARY := exchange-cli
BIN_DIR := bin
BIN := $(BIN_DIR)/$(BINARY)

GO ?= go

.PHONY: all build run test vet fmt clean

all: build

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN) .

run: build
	./$(BIN) $(ARGS)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

clean:
	rm -rf $(BIN_DIR)
