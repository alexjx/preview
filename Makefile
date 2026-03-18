BIN := bin/preview

.PHONY: build
build:
	@mkdir -p bin
	@go build -o $(BIN) ./cmd/preview

