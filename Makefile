run:
	go run ./cmd/api

test:
	go test ./...

race:
	go test -race ./...

fmt:
	gofmt -w ./cmd ./internal
