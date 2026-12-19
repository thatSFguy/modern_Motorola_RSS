.PHONY: check build
build:
	go build -o mrss ./cmd/mrss
check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt needed"; exit 1; }
	go vet ./...
	go test ./...
