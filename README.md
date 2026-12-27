# Vanish

API em **Go** para compartilhar uma senha ou um texto sensível que só pode ser lido **uma vez**.

Senha mandada por WhatsApp, Slack ou e-mail fica no histórico para sempre: no celular de quem mandou, no de quem recebeu e nos backups dos dois. Com o Vanish, você manda só o id do segredo. Quem recebe lê uma vez, e ele é apagado na mesma hora. O que ninguém ler vence em 24 horas.

> **Em construção:** o texto ainda é gravado legível no banco. A criptografia com KMS é a [próxima fase](https://github.com/marcelopinotti/secret-password-lambda/milestone/4). Até lá, não use com segredos reais.

## Arquitetura

![Usuário chama o API Gateway, que aciona a Lambda, que grava no DynamoDB e nos logs do CloudWatch. O Terraform cria tudo e guarda o state no S3.](https://raw.githubusercontent.com/marcelopinotti/secret-password-lambda/assets/arquitetura.png)

### Leitura única

![Criar grava o item. Revelar apaga o item e devolve o texto. Revelar de novo falha na condição e responde 404.](https://raw.githubusercontent.com/marcelopinotti/secret-password-lambda/assets/fluxo.png)

### Código

![cmd/local e cmd/lambda usam o mesmo handler, service e repository.](https://raw.githubusercontent.com/marcelopinotti/secret-password-lambda/assets/codigo.png)

Os três desenhos são editáveis: abra [`arquitetura.drawio`](https://github.com/marcelopinotti/secret-password-lambda/blob/assets/arquitetura.drawio), na branch `assets`, no [draw.io](https://app.diagrams.net), cada um em uma aba.

## Tecnologias

| Tecnologia | Para quê |
|---|---|
| **Go 1.26** | A API, com o roteador da biblioteca padrão (`net/http`) e logs em JSON com `slog` |
| **AWS Lambda** (arm64) | Roda a API sem servidor ligado o tempo todo |
| **API Gateway** (HTTP API) | URL pública, CORS e limite de requisições |
| **DynamoDB** | Guarda os segredos e garante a leitura única. O TTL limpa os vencidos |
| **CloudWatch Logs** | Logs por 7 dias, sem o texto nem o id do segredo |
| **Terraform** | Cria tudo na AWS, com ambientes `dev` e `prod` e state no S3 |
| **LocalStack** e **Docker** | DynamoDB na sua máquina, sem conta AWS |
| **golangci-lint** | Análise do código |

## Rodar local

Você precisa de Go 1.26, Docker, `make` e um token do [LocalStack](https://app.localstack.cloud). Não precisa de conta AWS.

```bash
git clone https://github.com/marcelopinotti/secret-password-lambda.git
cd secret-password-lambda
echo "LOCALSTACK_AUTH_TOKEN=seu-token" > .env

make up     # sobe o LocalStack e cria a tabela
make run    # API em http://localhost:8080
```

Em outro terminal:

```bash
curl -X POST localhost:8080/secrets -d '{"text":"minha-senha-123"}'
# {"expiresAt":"2026-12-28T03:48:11Z","id":"IEV2PJM3GXCUFB3G5IOUCVK3XV"}

curl -X POST localhost:8080/secrets/IEV2PJM3GXCUFB3G5IOUCVK3XV/reveal
# {"text":"minha-senha-123"}

curl -X POST localhost:8080/secrets/IEV2PJM3GXCUFB3G5IOUCVK3XV/reveal
# {"error":"segredo não encontrado"}
```

Troque o id pelo que a sua chamada devolver. Para desligar o LocalStack, use `make down`.

## Testes

| Comando | O que faz |
|---|---|
| `make test` | Testes unitários, sem Docker |
| `make test-integration` | Também testa contra o DynamoDB do LocalStack (precisa do `make up`) |
| `make lint` | `golangci-lint` |

O teste mais importante é o de integração que dispara **50 leituras simultâneas** do mesmo segredo e confere que só uma recebe o texto.

## API

| Rota | Status | Quando | Resposta |
|---|---|---|---|
| `POST /secrets` | `201` | Criado | `{"id": "...", "expiresAt": "..."}` |
| | `400` | JSON inválido, `text` vazio ou com mais de 10.000 caracteres | `{"error": "..."}` |
| `POST /secrets/{id}/reveal` | `200` | Primeira leitura | `{"text": "..."}` |
| | `404` | Já foi lido, venceu ou nunca existiu | `{"error": "segredo não encontrado"}` |

O corpo do `POST /secrets` é `{"text": "seu segredo"}`. O `reveal` não precisa de corpo. Um erro inesperado responde `500`, e na AWS o excesso de requisições responde `429`.

## Deploy na sua conta AWS

Você precisa de Terraform 1.10 ou mais novo, AWS CLI com credenciais configuradas, Go, `make` e `zip`.

**1. Crie um alerta de gasto.** No console da AWS, em *Billing > Budgets*, crie um orçamento de US$ 5 com aviso por e-mail.

**2. Crie o bucket do state.** É nele que o Terraform anota o que já criou. O nome precisa ser único no mundo todo:

```bash
BUCKET=vanish-tfstate-SEU-SUFIXO
aws s3api create-bucket --bucket $BUCKET --region us-east-1
aws s3api put-bucket-versioning --bucket $BUCKET \
  --versioning-configuration Status=Enabled
```

**3. Use o seu bucket.** Em [`infra/versions.tf`](infra/versions.tf), troque o valor de `bucket` pelo nome que você criou.

**4. Faça o deploy.**

```bash
make plan ENV=dev     # mostra o que vai mudar
make apply ENV=dev    # compila e cria tudo
```

**5. Teste.**

```bash
URL=$(terraform -chdir=infra output -raw api_url)
curl -X POST $URL/secrets -d '{"text":"abc"}'
```

Para produção, use `ENV=prod`. Os dois ambientes ficam na mesma conta, com recursos e state separados.

**Para apagar tudo** de um ambiente, inclusive os segredos guardados, rode `make destroy ENV=dev`. O bucket do state continua lá, porque foi criado à mão.

## Decisões técnicas

**Ler e apagar é uma operação só.** Com um `GetItem` seguido de um `DeleteItem`, duas pessoas clicando juntas poderiam ler o mesmo segredo. O `DeleteItem` condicional com `ReturnValues: ALL_OLD` apaga e devolve o item de uma vez, e o DynamoDB deixa só uma requisição vencer.

**Revelar é `POST`, e não `GET`.** WhatsApp, Slack e e-mail abrem links sozinhos para montar a prévia. Se a leitura fosse um `GET`, o robô da prévia queimaria o segredo antes de a pessoa ver.

**Sempre `404`, nunca `410`.** Um `410 Gone` contaria que aquele id já existiu. A resposta é a mesma para lido, vencido e inexistente.

**O código confere a validade.** O TTL do DynamoDB pode levar dias para apagar um item vencido, então a API recusa o segredo mesmo que ele ainda esteja na tabela.

**Um handler só para local e Lambda.** O `httpadapter` traduz o evento do API Gateway para uma requisição HTTP comum. O que os testes cobrem é o mesmo código que roda na AWS.

**Permissão mínima.** A Lambda só pode usar `PutItem` e `DeleteItem` na tabela do próprio ambiente, e só pode gravar no próprio log group.

**O id não aparece nos logs.** Quem tem o id consegue ler o segredo, então o log registra a rota (`/secrets/{id}/reveal`), e não a URL.

## Custo

Nada aqui tem mensalidade: tudo é cobrado por uso, e parado o projeto custa praticamente zero.

| Serviço | Cobrança |
|---|---|
| Lambda | 1 milhão de requisições grátis por mês |
| API Gateway | Cerca de US$ 1 por milhão de requisições |
| DynamoDB | Por leitura e gravação, menos de US$ 1 por milhão de gravações. Os primeiros 25 GB são grátis |
| CloudWatch Logs | Os primeiros 5 GB por mês são grátis |
| S3 | Centavos: o state tem poucos KB |

Valores aproximados para `us-east-1`. Confira na [calculadora da AWS](https://calculator.aws). A chave KMS da próxima fase vai ser o primeiro custo fixo, de cerca de US$ 1 por mês por ambiente.

## Estrutura

```
app/
  cmd/local/            servidor para rodar na máquina
  cmd/lambda/           entrada da Lambda
  internal/handler/     rotas, JSON e status
  internal/service/     regras de negócio
  internal/repository/  DynamoDB e memória (testes)
  internal/config/      variáveis de ambiente
infra/                  Terraform
localstack/             cria a tabela local
```
