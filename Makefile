.PHONY: all check build vet test bench fmt fmt-check sync-docs check-docs tidy

all: check

build:
	go build ./...

vet:
	go vet ./...

test:
	go test -race ./...

bench:
	go test -bench=. -benchmem ./testing_misc/086/solution

GOFMT := $(shell go env GOROOT)/bin/gofmt

fmt:
	$(GOFMT) -w .

fmt-check:
	@unformatted=$$($(GOFMT) -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

sync-docs:
	go run scripts/sync_readmes.go

check-docs:
	go run scripts/sync_readmes.go -check

tidy:
	go mod tidy

check: fmt-check build vet test check-docs
