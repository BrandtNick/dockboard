BIN := bin/dockboard

.PHONY: build run test lint fmt clean

build:
	go build -o $(BIN) ./cmd/dockboard

run:
	go run ./cmd/dockboard

test:
	go test ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .

clean:
	rm -rf bin
