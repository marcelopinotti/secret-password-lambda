LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: run test test-integration lint

# precisa do LocalStack no ar (make up)
run: export TABLE_NAME = vanish-secrets-local
run: export AWS_ENDPOINT_URL = http://localhost:4566
run: export AWS_REGION = us-east-1
run: export AWS_ACCESS_KEY_ID = test
run: export AWS_SECRET_ACCESS_KEY = test
run:
	cd app && go run ./cmd/local

test:
	cd app && go test -race -cover ./...

# precisa do LocalStack no ar (make up)
test-integration:
	cd app && go test -tags=integration -race ./...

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

# Define 'dev' como ambiente padrão caso você rode apenas 'make plan'
ENV ?= dev

# Caminhos dos arquivos de configuração por ambiente
TFVARS_FILE = envs/$(ENV).tfvars

.PHONY: init plan apply destroy

init:
	terraform -chdir=infra init -reconfigure -backend-config="key=vanish/$(ENV).tfstate"

plan: init build
	terraform -chdir=infra plan -var-file=$(TFVARS_FILE) -var="env=$(ENV)"

apply: init build
	terraform -chdir=infra apply -var-file=$(TFVARS_FILE) -var="env=$(ENV)"

destroy: init build
	terraform -chdir=infra destroy -var-file=$(TFVARS_FILE) -var="env=$(ENV)"

.PHONY: build clean

# gera app/bootstrap e infra/lambda.zip (o pacote que o Terraform envia para a Lambda)
build:
	cd app && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -ldflags="-s -w" -o bootstrap ./cmd/lambda
	zip -j infra/lambda.zip app/bootstrap

clean:
	rm -f app/bootstrap infra/lambda.zip