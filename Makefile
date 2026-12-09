BINARY  := tiktok-wrapped
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build run test lint sample screenshots clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

run: build
	./$(BINARY) testdata/sample_export.json

test:
	go test -race -cover ./...

lint:
	gofmt -l . | (! grep .) || (echo "run gofmt -w ." && exit 1)
	go vet ./...

sample:
	python3 scripts/gen_sample.py > testdata/sample_export.json

screenshots:
	./scripts/screenshots.sh

clean:
	rm -rf $(BINARY) dist/
