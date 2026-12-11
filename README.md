# tarefas-go

Busca de endereço por CEP usando a API [ViaCEP](https://viacep.com.br), com uma página HTML simples servida em Go.

## Requisitos

- Go 1.27+

## Rodando

```sh
go run .
```

Acesse http://localhost:8081 e digite um CEP (com ou sem traço).

## Configuração

A única variável é `PORTA`, que define a porta do servidor (padrão `8081`). Veja `.env.example`.

O Go não lê `.env` sozinho, então exporte a variável antes de rodar:

```sh
cp .env.example .env
set -a && . ./.env && set +a
go run .
```

Ou direto na linha de comando:

```sh
PORTA=9000 go run .
```

## Testes

```sh
go test ./...
```

## Estrutura

- `main.go`: servidor HTTP e handler da página
- `viacep.go`: validação do CEP e cliente da ViaCEP
- `templates/index.html`: página
- `exercicios/`: exercícios avulsos de estudo
