# backend_go_course

## Objetivo
Projeto de exemplo para uma API de e-commerce simples que demonstra:
- CRUD básico de produtos
- Criação de pedidos com itens e gerenciamento transacional
- Integração com PostgreSQL e uso de migrations

## Tecnologias e libs
- Linguagem: Go (veja [go.mod](go.mod))
- Router: github.com/go-chi/chi (usado em [`Application`](cmd/application/main.go))
- Driver DB: github.com/jackc/pgx/v5 (conexão em [`main`](cmd/api/main.go))
- Geração de queries: sqlc (config em [sqlc.yaml](sqlc.yaml))
- Container DB: [docker-compose.yaml](docker-compose.yaml)

Principais arquivos de configuração:
- [.env](.env)
- [sqlc.yaml](sqlc.yaml)
- [docker-compose.yaml](docker-compose.yaml)

## Organização do projeto (pastas)
- [cmd/api/main.go](cmd/api/main.go) — ponto de entrada da API (inicializa logger, conexão DB e aplica `Application`).
  - símbolo: [`main`](cmd/api/main.go)
- [cmd/application/main.go](cmd/application/main.go) — monta rotas e servidor HTTP.
  - símbolo: [`Application`](cmd/application/main.go)
- internal/
  - [adapters/postgresql/sqlc](internal/adapters/postgresql/sqlc) — código gerado pelo sqlc (models: [models.go](internal/adapters/postgresql/sqlc/models.go), queries: [queries.sql.go](internal/adapters/postgresql/sqlc/queries.sql.go), SQL: [queries.sql](internal/adapters/postgresql/sqlc/queries.sql))
  - [adapters/postgresql/migrations](internal/adapters/postgresql/migrations) — migrations SQL (ex.: [000001_create_products_table.up.sql](internal/adapters/postgresql/migrations/000001_create_products_table.up.sql))
  - [products](internal/products) — handlers e services para produtos
    - serviço: [`ProductService`](internal/products/services/services.go)
    - handler: [`Handler`](internal/products/handlers/handlers.go)
  - [orders](internal/orders) — modelos, handlers e services para pedidos
    - modelo: [`CreateOrderParams`](internal/orders/models.go)
    - serviço: [`OrderService`](internal/orders/services/services.go)
    - handler: [internal/orders/handlers/handlers.go](internal/orders/handlers/handlers.go)
  - [json utils](internal/json/json.go) — leitura/escrita JSON
  - [env util](internal/env/env.go) — leitura de variáveis de ambiente

## Próximos passos
- Implementar atualização de estoque ao confirmar um pedido (TODO em [`OrderService`](internal/orders/services/services.go)).
- Adicionar testes unitários para services e handlers usando a interface gerada pelo sqlc.
- Adicionar CI (linters, go vet, testes) e scripts de migração automatizados.
- Melhorar tratamento de erros e logging estruturado.
