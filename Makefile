.PHONY: build test clean

build:
	go build -o pdf-ocr ./cmd/pdf-ocr

test:
	go test -race ./...

clean:
	rm -f pdf-ocr
