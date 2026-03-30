# Desafio: CEP + Clima no Google Cloud Run

## Objetivo

Desenvolver um sistema em **Go** que receba um **CEP**, identifique a **cidade** correspondente e retorne o **clima atual** (temperatura em graus **Celsius**, **Fahrenheit** e **Kelvin**). O requisito final é que este sistema esteja **publicado e acessível no Google Cloud Run**.

---

## Requisitos funcionais

| Requisito | Descrição |
|-----------|-----------|
| **Entrada** | O sistema deve receber um CEP válido de **8 dígitos**. |
| **Identificação de localização** | Buscar o CEP para encontrar o nome da localização (**cidade**). |
| **Consulta de clima** | A partir da localização, consultar a **temperatura atual**. |
| **Conversão** | Retornar as temperaturas formatadas em **Celsius**, **Fahrenheit** e **Kelvin**. |

---

## Especificações da API (contrato)

### Cenário 1: Sucesso

- **Código HTTP:** `200`
- **Response body:**

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

### Cenário 2: Falha (formato inválido)

- **Condição:** CEP sem 8 dígitos ou com caracteres inválidos.
- **Código HTTP:** `422`
- **Mensagem:** `invalid zipcode`

### Cenário 3: Falha (CEP não encontrado)

- **Condição:** CEP com formato correto, mas inexistente na base de dados.
- **Código HTTP:** `404`
- **Mensagem:** `can not find zipcode`

---

## Fórmulas de conversão

| De → Para | Fórmula |
|-----------|---------|
| Celsius → Fahrenheit | **F = C × 1.8 + 32** |
| Celsius → Kelvin | **K = C + 273** |

---

## APIs externas sugeridas

| Dado | API sugerida |
|------|----------------|
| **Localização (CEP → cidade)** | [ViaCEP](https://viacep.com.br/) |
| **Temperatura** | [WeatherAPI](https://www.weatherapi.com/) (ou similar) |

---

## Requisitos de infraestrutura e deploy

- **Docker:** O projeto deve possuir um `Dockerfile` para containerização.
- **Cloud Run:** A aplicação deve ser implantada no **Google Cloud Run** (pode utilizar o free tier).
- **Testes:** Testes automatizados que comprovem as **conversões** e as **requisições**.

---

## Entregável

- **Código-fonte:** link do repositório no GitHub.
- **URL de acesso:** endereço ativo da aplicação no Google Cloud Run (**deve constar no README**).
- **Testes:** projeto com testes automatizados.

---

## Regras de entrega

- **Repositório exclusivo:** apenas este projeto.
- **Branch principal:** todo o código na branch `main`.
- **README** deve conter:
  - URL do sistema no Cloud Run;
  - instruções para rodar **testes** e a **aplicação localmente via Docker**.

---

## Implementação (este repositório)

- **Estrutura de pastas:** `cmd/server` (entrada), `internal/config`, `internal/httpapi` (rotas e handlers), `internal/cep` (validação e ViaCEP), `internal/weather` (WeatherAPI), `internal/temperature` (conversões).
- **API HTTP:** `GET /weather?cep=XXXXXXXX` — o CEP deve resultar em **8 dígitos** após normalização; são aceitos apenas dígitos e hífen (ex.: `01310-100`).
- **Health check:** `GET /healthz` responde `200` e corpo `ok`.
- **Variáveis de ambiente:** `WEATHER_API_KEY` (obrigatória — [WeatherAPI](https://www.weatherapi.com/)); `PORT` opcional (padrão **8080**, como no Cloud Run).

### Rodar localmente (sem Docker)

```bash
export WEATHER_API_KEY=sua_chave_weatherapi
go run ./cmd/server
```

Exemplo:

```bash
curl -s "http://localhost:8080/weather?cep=01310100"
```

---

## URL da aplicação (Cloud Run)

> **Preencha após o deploy:**

```
https://SUA-SERVICO-REGION-PROJECT.run.app
```

---

## Como rodar localmente (Docker)

> **Ajuste os comandos conforme o nome da imagem e da porta exposta no seu `Dockerfile`.**

```bash
# Build da imagem
docker build -t cep-clima:latest .

# Executar o container (ex.: porta 8080 — Cloud Run usa geralmente 8080)
docker run -p 8080:8080 \
  -e WEATHER_API_KEY=sua_chave_weatherapi \
  cep-clima:latest
```

Defina as variáveis de ambiente necessárias (ex.: chave da WeatherAPI) conforme documentado no código.

---

## Como rodar os testes

```bash
go test ./... -v
```

Ou, se o projeto usar `Makefile`:

```bash
make test
```

*(Adapte se o repositório usar outro fluxo.)*

---

## Repositório

> **Preencha com o link do GitHub:**

`https://github.com/luizffdemoraes/deploy-cloud-run`
