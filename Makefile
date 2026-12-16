LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: run test lint

run:
	cd app && go run ./cmd/local

test:
	cd app && go test -race -cover ./...

lint:
	cd app && $(LINT) run ./...
