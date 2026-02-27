.PHONY: build test test-short test-cover bench lint clean docker compose-up compose-down run

BIN_DIR := bin
BINARY := $(BIN_DIR)/cine-server

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BINARY) ./cmd/cine-server

test:
	go test -race -v ./...

test-short:
	go test -race -short ./...

test-cover:
	go test -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html

bench:
	go test -bench=. -benchmem ./internal/cache/... ./internal/handler/...

lint:
	golangci-lint run ./...

clean:
	rm -rf $(BIN_DIR) coverage.txt coverage.html

docker:
	docker build -f docker/Dockerfile -t cine-catalog:latest .

compose-up:
	docker compose up -d

compose-down:
	docker compose down -v

run: build
	$(BINARY)
