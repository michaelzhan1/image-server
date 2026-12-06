GO := go
SRC := $(shell find . -name './backend/*.go' -type f)

BIN := bin/image-server

.PHONY: all
all: $(BIN)

$(BIN): $(SRC)
	mkdir -p bin
	cd backend && go build -o ../bin/image-server ./cmd/main && cd ..

.PHONY: run
run: $(BIN)
	$(BIN)

.PHONY: clean
clean:
	rm -rf bin