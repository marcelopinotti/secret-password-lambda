LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: run test lint

run:
	cd app && go run ./cmd/local

test:
	cd app && go test -race -cover ./...

lint:
	cd app && $(LINT) run ./...

.PHONY: up down

# espera o init.sh terminar (tabela criada), não só o container subir
up:
	docker compose up -d
	@until curl -sf localhost:4566/_localstack/init/ready | grep -q '"completed": true'; do sleep 1; done
	@echo "LocalStack pronto"

down:
	docker compose down
