.PHONY: build test fmt lint vet all

all: lint vet build

build:
	go build -o spm .

test:
	go test ./...

# fmt auto-formats all Go source files.
fmt:
	gofmt -w .

# lint checks for unformatted files without modifying them (used in CI).
lint:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files (run 'make fmt' to fix):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	go vet ./...
