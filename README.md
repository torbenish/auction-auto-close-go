# Leilões - fechamento automático

Projeto do desafio Go Expert. Quando um leilão é criado, uma goroutine espera o tempo configurado e depois muda o status dele para fechado no MongoDB.

## Como rodar

```
docker compose up --build
```

A API fica em http://localhost:8080.

## Configurar o tempo do leilão

Edite a variável `AUCTION_INTERVAL` no arquivo `cmd/auction/.env`:

```
AUCTION_INTERVAL=20s
```

Aceita valores como `30s`, `5m` ou `1h`. Se não for definida ou for inválida, usa 5 minutos. Depois de mudar, rode o `docker compose up --build` de novo.

## Como testar

Criar um leilão:

```
curl -X POST localhost:8080/auction -H "Content-Type: application/json" \
  -d '{"product_name":"Notebook","category":"Eletronicos","description":"Notebook em ótimo estado","condition":1}'
```

Pegar o id:

```
curl "localhost:8080/auction?status=0"
```

Consultar o leilão (status 0 = aberto, 1 = fechado):

```
curl localhost:8080/auction/<id>
```

Depois do tempo configurado, consulte de novo e o status vai estar 1.

## Teste automatizado

Precisa do MongoDB rodando:

```
docker compose up -d mongodb
go test ./internal/infra/database/auction/ -v
```

O teste cria um leilão de 2 segundos, confere que está aberto, espera e confere que fechou sozinho.

A implementação está em `internal/infra/database/auction/create_auction.go`.