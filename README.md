# Stress Test CLI (Go)

CLI em Go para realizar testes de carga em um servico web via requisicoes HTTP.

## Parametros

- `--url` (obrigatorio): URL do servico a ser testado
- `--requests` (obrigatorio): numero total de requisicoes
- `--concurrency` (obrigatorio): numero de chamadas simultaneas

## Rodar localmente (opcional)

Requer Go 1.22+.

```bash
go run . --url=http://google.com --requests=1000 --concurrency=10
```

## Build e execucao via Docker (obrigatorio)

### Build

```bash
docker build -t stress-test-go .
```

### Executar

```bash
docker run --rm stress-test-go --url=http://google.com --requests=1000 --concurrency=10
```

## Relatorio

Ao final, o programa imprime no console:

- tempo total de execucao
- total de requests (esperado e realizado)
- quantidade de status 200
- distribuicao dos demais status HTTP (ex: 404, 500, etc.)
- distribuicao de erros de transporte (DNS, timeout, etc.), quando existirem
