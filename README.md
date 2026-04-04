# Desafio: CEP + Clima no Google Cloud Run

Sistema em **Go** que recebe um **CEP**, obtém a **cidade** (ViaCEP) e retorna o **clima atual** em **Celsius**, **Fahrenheit** e **Kelvin**, com deploy no **Google Cloud Run**.

---

## Índice

1. [Objetivo e requisitos do desafio](#objetivo-e-requisitos-do-desafio)  
2. [Contrato da API e fórmulas](#contrato-da-api-e-fórmulas)  
3. [Este repositório](#este-repositório)  
4. [Variável WEATHER_API_KEY](#variável-weather_api_key)  
5. [Executar localmente](#executar-localmente)  
6. [Testes](#testes)  
7. [Deploy no Google Cloud Run](#deploy-no-google-cloud-run)  
8. [Remover recursos (destroy)](#remover-recursos-destroy)  
9. [URL da aplicação (produção)](#url-da-aplicação-produção)  
10. [Postman (collection)](#postman-collection)  
11. [Repositório GitHub](#repositório-github)  

---

## Objetivo e requisitos do desafio

### Objetivo

O requisito final é o sistema **publicado e acessível no Google Cloud Run**.

### Requisitos funcionais

| Requisito | Descrição |
|-----------|-----------|
| **Entrada** | CEP válido de **8 dígitos**. |
| **Localização** | Buscar o CEP e obter a **cidade**. |
| **Clima** | Consultar a **temperatura atual**. |
| **Conversão** | Retornar **Celsius**, **Fahrenheit** e **Kelvin**. |

### Infraestrutura e entrega

| Item | Descrição |
|------|-----------|
| **Docker** | `Dockerfile` para containerização. |
| **Cloud Run** | Aplicação implantada no **Google Cloud Run**. |
| **Testes** | Automatizados (conversões e requisições). |
| **README** | URL do Cloud Run + instruções de testes e execução local (incluindo Docker). |

**Regras:** repositório exclusivo do projeto; código na branch `main`; link do GitHub e **URL ativa** no Cloud Run documentada neste arquivo.

---

## Contrato da API e fórmulas

### Endpoints desta implementação

| Método | Rota | Descrição |
|--------|------|-----------|
| `GET` | `/weather?cep=XXXXXXXX` | Clima e temperaturas (CEP com 8 dígitos após normalização; aceita dígitos e hífen, ex.: `01310-100`). |
| `GET` | `/healthz` | Saúde do serviço: `200` e corpo `ok` (recomendado em **local** e Docker). |
| `GET` | `/health` | Mesmo comportamento que `/healthz`. Na **URL pública do Cloud Run**, use **`/health`** para o health check (o path `/healthz` pode ser tratado na borda e não chegar ao container). |

### Cenário 1 — Sucesso (`200`)

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

*(O exemplo numérico de `temp_K` no enunciado pode diferir da fórmula **K = C + 273**; o código segue a tabela de fórmulas abaixo.)*

### Cenário 2 — Formato inválido (`422`)

Corpo texto: `invalid zipcode`.

### Cenário 3 — CEP não encontrado (`404`)

Corpo texto: `can not find zipcode`.

### Fórmulas

| De → Para | Fórmula |
|-----------|---------|
| Celsius → Fahrenheit | **F = C × 1.8 + 32** |
| Celsius → Kelvin | **K = C + 273** |

### APIs externas sugeridas

| Dado | API |
|------|-----|
| CEP → cidade | [ViaCEP](https://viacep.com.br/) |
| Temperatura | [WeatherAPI](https://www.weatherapi.com/) |

---

## Este repositório

| Caminho | Função |
|---------|--------|
| `cmd/server` | Entrada da aplicação |
| `internal/config` | `PORT`, `WEATHER_API_KEY` |
| `internal/httpapi` | Rotas e handlers HTTP |
| `internal/cep` | Validação e ViaCEP |
| `internal/weather` | Cliente WeatherAPI |
| `internal/temperature` | Conversões |
| `Dockerfile` | Imagem de produção |
| `scripts/deploy-cloud-run.sh` | Deploy no Cloud Run via `gcloud` |
| `scripts/destroy-cloud-run.sh` | Remove o serviço Cloud Run (destroy) |
| `collection/` | Collection e environments Postman |

**Variáveis de ambiente:** `WEATHER_API_KEY` (obrigatória em runtime); `PORT` opcional (padrão **8080**).

---

## Variável WEATHER_API_KEY

**Ordem no deploy (`scripts/deploy-cloud-run.sh`):** usa primeiro a variável **já exportada no ambiente** (ex.: `export` no `~/.bashrc`). Se não estiver definida, carrega o arquivo **`.env`** na raiz (modelo em `.env.example`). **Nunca commite** a chave real no Git.

- **Máquina:** `export WEATHER_API_KEY='sua_chave'` no `~/.bashrc` ou no shell; em terminal novo use `source ~/.bashrc` se necessário.
- **Arquivo:** `cp .env.example .env` e preencha `WEATHER_API_KEY=`.

O deploy envia esse valor ao Cloud Run com `--set-env-vars`. Para cenários mais seguros em produção, use [Secret Manager](https://cloud.google.com/secret-manager/docs/creating-and-accessing-secrets).

---

## Executar localmente

### Com Go (sem Docker)

```bash
export WEATHER_API_KEY=sua_chave_weatherapi
go run ./cmd/server
```

Exemplo:

```bash
curl -s "http://localhost:8080/weather?cep=01310100"
```

Com variáveis no `.env`: `set -a && source .env && set +a && go run ./cmd/server`.

Se a porta **8080** estiver ocupada: `PORT=8081 go run ./cmd/server` e use `http://localhost:8081` nos testes.

### Com Docker

```bash
docker build -t cep-clima:latest .

docker run -p 8080:8080 \
  -e WEATHER_API_KEY=sua_chave_weatherapi \
  cep-clima:latest
```

---

## Testes

```bash
go test ./... -v
```

---

## Deploy no Google Cloud Run

Build da imagem ocorre na **nuvem** a partir do `Dockerfile` (`gcloud run deploy --source`).

### Pré-requisitos

1. Projeto GCP com **faturamento** associado (conta aberta no projeto).  
2. [Google Cloud SDK](https://cloud.google.com/sdk/docs/install) (`gcloud`).  
3. `WEATHER_API_KEY` disponível (ambiente ou `.env`), conforme [acima](#variável-weather_api_key).

### 1. Autenticação e projeto

```bash
gcloud auth login
gcloud config set project SEU_PROJECT_ID
```

### 2. Habilitar APIs

```bash
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com
```

Se aparecer erro de **billing** / **Billing account is not open**, vincule uma [conta de faturamento](https://console.cloud.google.com/billing) ao projeto e repita este passo.

### 3. Deploy (script recomendado)

Na **raiz** do repositório:

```bash
./scripts/deploy-cloud-run.sh
```

Opcional — sobrescrever projeto, região e nome do serviço:

```bash
export GCP_PROJECT_ID=seu-project-id
export GCP_REGION=southamerica-east1
export CLOUD_RUN_SERVICE=cep-clima
./scripts/deploy-cloud-run.sh
```

Padrões no script: `GCP_PROJECT_ID=spartan-concord-475421-g8`, `GCP_REGION=southamerica-east1`, `CLOUD_RUN_SERVICE=cep-clima`.

### Deploy manual (equivalente)

```bash
set -a && source .env && set +a
gcloud run deploy cep-clima \
  --source . \
  --region southamerica-east1 \
  --allow-unauthenticated \
  --set-env-vars "WEATHER_API_KEY=${WEATHER_API_KEY}"
```

- **`--allow-unauthenticated`:** acesso público à API (adequado ao desafio e a testes com `curl`).

Ao final, o `gcloud` exibe a **Service URL**.

### Conferir após o deploy

```bash
curl -sS "https://cep-clima-534140641897.southamerica-east1.run.app/health"
curl -sS "https://cep-clima-534140641897.southamerica-east1.run.app/weather?cep=01310100"
```

### Atualizar variáveis no serviço

```bash
set -a && source .env && set +a
gcloud run services update cep-clima \
  --region southamerica-east1 \
  --set-env-vars "WEATHER_API_KEY=${WEATHER_API_KEY}"
```

### Remover recursos (destroy)

Remove o **serviço Cloud Run** (a URL pública deixa de responder). **Não** exige `WEATHER_API_KEY`.

**Script (recomendado)** — mesmos padrões de projeto, região e nome do que em `deploy-cloud-run.sh`:

```bash
./scripts/destroy-cloud-run.sh
```

Por padrão o `gcloud` pede confirmação. Para executar **sem** prompt interativo:

```bash
./scripts/destroy-cloud-run.sh --quiet
```

Sobrescrever projeto, região ou nome do serviço:

```bash
export GCP_PROJECT_ID=seu-project-id
export GCP_REGION=southamerica-east1
export CLOUD_RUN_SERVICE=cep-clima
./scripts/destroy-cloud-run.sh --quiet
```

**Comando equivalente (apenas `gcloud`):**

```bash
gcloud config set project spartan-concord-475421-g8

gcloud run services delete cep-clima \
  --region southamerica-east1 \
  --project spartan-concord-475421-g8
```

Use `--quiet` no final se não quiser confirmação interativa.

**Limpeza opcional (Artifact Registry):** o deploy com `--source` armazena imagens construídas na região. Para **listar** repositórios:

```bash
gcloud artifacts repositories list --location=southamerica-east1 --project=spartan-concord-475421-g8
```

Para **apagar um repositório** (remove todas as imagens dentro dele; irreversível), substitua `NOME_DO_REPO` pelo nome listado (comum: `cloud-run-source-deploy`):

```bash
gcloud artifacts repositories delete NOME_DO_REPO \
  --location=southamerica-east1 \
  --project=spartan-concord-475421-g8
```

Desabilitar APIs (`gcloud services disable ...`) costuma ser desnecessário só para “apagar o app”; o serviço Cloud Run é o que expõe a URL.

---

## URL da aplicação (produção)

**Service URL** (Cloud Run, `southamerica-east1`):

```
https://cep-clima-534140641897.southamerica-east1.run.app
```

**Teste rápido (curl):**

```bash
curl -sS "https://cep-clima-534140641897.southamerica-east1.run.app/health"
curl -sS "https://cep-clima-534140641897.southamerica-east1.run.app/weather?cep=01310100"
```

- `GET /health` → corpo `ok`
- `GET /weather?cep=01310100` → JSON com `temp_C`, `temp_F`, `temp_K`

---

## Postman (collection)

Arquivos na pasta **`collection/`**:

| Arquivo | Uso |
|---------|-----|
| `CEP-Clima.postman_collection.json` | Collection: `GET /health`, clima com CEP válido, CEP inválido (`422`), CEP não encontrado (`404`). |
| `Local.postman_environment.json` | `baseUrl` = `http://localhost:8080` |
| `Cloud.postman_environment.json` | `baseUrl` = URL de produção (atualize se o deploy mudar) |

**Importar no Postman**

1. **Import** → selecione `CEP-Clima.postman_collection.json`.  
2. Importe também `Local.postman_environment.json` e `Cloud.postman_environment.json`.  
3. Selecione o **environment** (Local ou Cloud Run) antes de enviar as requisições.

**Variável `baseUrl`**

- **Local:** com o servidor em exec (`go run` ou Docker). Se **8080** estiver ocupada, use `PORT=8081` na API e altere `baseUrl` para `http://localhost:8081` no environment Local.  
- **Cloud:** o `baseUrl` em `Cloud.postman_environment.json` aponta para a Service URL atual; ajuste se você redeployar com outro endereço.

A chave WeatherAPI **não** vai no Postman — apenas no servidor (`WEATHER_API_KEY`).

---

## Repositório GitHub

`https://github.com/luizffdemoraes/deploy-cloud-run`
