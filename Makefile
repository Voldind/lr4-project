BIN := bin/lr4

.PHONY: build clean run1 run2 run3 test bench

build:
	go build -o $(BIN) ./cmd

clean:
	rm -rf bin

run1:
	go run ./cmd/main.go -task=1 -workers=8 -iters=5000

run2:
	go run ./cmd/main.go -task=2 -size=2000000 -workers=8

run3:
	go run ./cmd/main.go -task=3

test:
	go test -v -race ./...

bench:
	go test -bench=. -benchmem ./...