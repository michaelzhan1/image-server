GO := go
SRC := $(shell find . -name '*.go' -type f)

BIN := bin/image-server

.PHONY: all
all: $(BIN)

$(BIN): $(SRC)
	mkdir -p bin
	go build -o bin/image-server ./cmd/main

.PHONY: run
run: $(BIN)
	$(BIN)

.PHONY: clean
clean:
	rm -rf bin