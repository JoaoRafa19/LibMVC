# libmvc

Aplicacao MVC em Go para gerenciamento de usuarios, livros e emprestimos.

## Stack

- Go
- Gin
- PostgreSQL
- SQLC

## Executando localmente

1. Ajuste as variaveis do arquivo `.env`.
2. Suba o banco de dados com `docker compose -f Docker-compose.yaml up -d`.
3. Inicie a API com `make run`.

## Endpoints e telas

O projeto expoe rotas HTTP para usuarios, livros e emprestimos, alem de paginas renderizadas a partir de templates HTML.
