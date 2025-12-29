# backend_go_course

## Objetivo
Projeto de exemplo para uma API de e-commerce simples que demonstra:
- CRUD básico de produtos
- Criação de pedidos com itens e gerenciamento transacional
- Integração com PostgreSQL e uso de migrations

## Tecnologias e libs
- Linguagem: Go
- Router: Chi ([`Chi`](github.com/go-chi/chi))
- Driver DB: ([`Pgx`](github.com/jackc/pgx/v5))
- Geração de queries: ([`Sqlc`](https://docs.sqlc.dev/en/stable/tutorials/getting-started-postgresql.html))
- Container DB: ([`Docker`](https://www.docker.com/))

## Organização do projeto
- [cmd/api/main.go](cmd/api/main.go) — ponto de entrada da API (inicializa logger, conexão DB e aplica `Application`).
- [cmd/application/main.go](cmd/application/main.go) — monta rotas e servidor HTTP.
- internal/
  - [adapters/postgresql/sqlc](internal/adapters/postgresql/sqlc) — código gerado pelo sqlc (models, queries, SQL)
  - [adapters/postgresql/migrations](internal/adapters/postgresql/migrations) — migrations SQL
  - [products](internal/products) — handlers e services para produtos
    - serviço: [`ProductService`]
    - handler: [`Handler`]
  - [orders](internal/orders) — modelos, handlers e services para pedidos
    - modelo: [`CreateOrderParams`]
    - serviço: [`OrderService`]
    - handler: [internal/orders/handlers/handlers.go]
  - [json utils](internal/json/json.go) — leitura/escrita JSON
  - [env util](internal/env/env.go) — leitura de variáveis de ambiente

## Próximos passos
- Implementar atualização de estoque ao confirmar um pedido.
- Adicionar testes unitários para services e handlers usando a interface gerada pelo sqlc.
- Adicionar CI (linters, go vet, testes) e scripts de migração automatizados.
- Melhorar tratamento de erros e logging estruturado.
