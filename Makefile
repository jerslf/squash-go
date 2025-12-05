run:
	go run ./cmd/squash/main.go

build:
	go build -o todo ./cmd/squash

clean:
	rm -f squash

test:
	go test ./...