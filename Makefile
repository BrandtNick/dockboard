BIN := bin/dashy

.PHONY: build run test lint fmt clean

build:
	go build -o $(BIN) ./cmd/dashy

run:
	go run ./cmd/dashy

test:
	go test ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .

clean:
	rm -rf bin
