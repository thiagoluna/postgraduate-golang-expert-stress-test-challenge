# Stress Test CLI em Go

CLI para realizar testes de carga em serviços web. O usuário informa a URL, o número total de requisições e a quantidade de chamadas simultâneas, e ao final é exibido um relatório da execução.

## Parâmetros

| Flag | Atalho | Descrição | Obrigatório |
|---|---|---|---|
| `--url` | `-u` | URL do serviço a ser testado | sim |
| `--requests` | `-r` | Número total de requisições | sim |
| `--concurrency` | `-c` | Número de chamadas simultâneas (padrão `1`) | não |

## Como funciona

1. Os parâmetros são lidos com o **Cobra** (`cmd/root.go`).
2. Um channel `jobs` é preenchido com exatamente `--requests` itens e fechado.
3. São criados `--concurrency` workers (goroutines). Cada worker consome o channel `jobs` com `range` e faz uma requisição `GET` para cada item. Isso garante que nunca existam mais que `--concurrency` requisições simultâneas e que o total de requisições seja exato.
4. O status HTTP de cada requisição é enviado para o channel `results`. Um `sync.WaitGroup` aguarda todos os workers terminarem.
5. Os resultados são agregados e o relatório é impresso.

Detalhes:

- Redirects são seguidos (ex: `http://google.com` → `http://www.google.com` conta como 200). Se o limite de 10 redirects for atingido, conta o status da última resposta (ex: 302).
- Requisições sem resposta HTTP (DNS inválido, conexão recusada, timeout de 30s) são contadas em **Erros (sem resposta HTTP)**.

## Estrutura

```
main.go                           # chama cmd.Execute()
cmd/root.go                       # comando Cobra: flags e validação
internal/loadtest/loadtest.go     # execução do teste (worker pool com channels e WaitGroup)
internal/loadtest/report.go       # struct do relatório e impressão no console
internal/loadtest/loadtest_test.go
```

## Executando com Docker

Pré-requisito: Docker.

Build da imagem:

```bash
docker build -t stresstest .
```

Execução:

```bash
docker run stresstest --url=http://google.com --requests=1000 --concurrency=10
```

Ajuda:

```bash
docker run stresstest --help
```

> Para testar um serviço rodando na sua máquina, use `host.docker.internal` no lugar de `localhost`, ex: `--url=http://host.docker.internal:8080`.

### Exemplo de saída

```
Iniciando teste: http://google.com | requests=200 | concurrency=10
========== RELATÓRIO ==========
Tempo total:              23.497s
Total de requests:        200
Requests com status 200:  169
Outros status HTTP:
  301: 1
  302: 30
Erros (sem resposta HTTP): 0
===============================
```

> O Google costuma bloquear tráfego automatizado redirecionando para uma página anti-robô, por isso aparecem status 302 em testes maiores.

## Executando localmente (sem Docker)

Pré-requisito: Go 1.27+.

```bash
go run . --url=http://google.com --requests=100 --concurrency=10
```

## Testes automatizados

```bash
go test ./...
```

Os testes usam `httptest` e cobrem: número exato de requisições, distribuição de status (200/404/500), limite de concorrência, redirects (seguidos e em loop) e erros de conexão.
