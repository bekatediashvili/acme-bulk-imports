BIN := acme-imports

.PHONY: build vet test run-janitor run-books fmt clean

build:
	go build -o $(BIN) .

vet:
	go vet ./...

test:
	go test ./...

fmt:
	gofmt -w .

run-janitor: build
	ACME_IMPORTS_RUNTIME=acme-imports-janitor ./$(BIN)

run-books: build
	ACME_IMPORTS_RUNTIME=acme-imports-book-consumer ./$(BIN)

clean:
	rm -f $(BIN)
