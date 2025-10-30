# Sistema de Leilão com Fechamento Automático

Sistema de leilão desenvolvido em Go com funcionalidade de fechamento automático de leilões baseado em tempo configurável.

## 📋 Descrição

Este projeto implementa um sistema completo de leilões com as seguintes funcionalidades:

- ✅ Criação de leilões
- ✅ Cadastro de lances (bids)
- ✅ Consulta de leilões e lances
- ✅ **Fechamento automático de leilões** baseado em tempo configurável
- ✅ Validação de lances em leilões fechados
- ✅ Identificação do lance vencedor

## 🚀 Funcionalidade Principal: Fechamento Automático

O sistema implementa um mecanismo de fechamento automático de leilões usando **goroutines**, que oferece:

### Como Funciona

1. **Criação do Leilão**: Quando um leilão é criado, uma goroutine é automaticamente iniciada
2. **Cálculo do Tempo**: O sistema calcula o tempo de duração baseado na variável de ambiente `AUCTION_DURATION`
3. **Espera Assíncrona**: A goroutine aguarda o tempo configurado sem bloquear outras operações
4. **Fechamento Automático**: Após o tempo expirar, o leilão é automaticamente fechado (status alterado para `Completed`)
5. **Múltiplos Leilões**: O sistema suporta múltiplos leilões simultâneos, cada um com sua própria goroutine

### Arquivos Modificados

- `internal/entity/auction_entity/auction_entity.go`: Interface atualizada com método `UpdateAuction`
- `internal/infra/database/auction/create_auction.go`: Implementação da funcionalidade de fechamento automático
- `internal/infra/database/auction/create_auction_test.go`: Testes automatizados

## 🛠️ Tecnologias Utilizadas

- **Go 1.20+**
- **MongoDB**: Banco de dados
- **Gin**: Framework web
- **Docker & Docker Compose**: Containerização
- **Goroutines**: Concorrência para fechamento automático
- **Testify**: Testes automatizados

## 📦 Estrutura do Projeto

```
.
├── cmd/
│   └── auction/
│       ├── main.go           # Ponto de entrada da aplicação
│       ├── .env              # Variáveis de ambiente
│       └── .env.example      # Exemplo de configuração
├── configuration/
│   ├── database/
│   │   └── mongodb/          # Configuração do MongoDB
│   ├── logger/               # Configuração de logs
│   └── rest_err/             # Tratamento de erros
├── internal/
│   ├── entity/               # Entidades do domínio
│   │   ├── auction_entity/
│   │   ├── bid_entity/
│   │   └── user_entity/
│   ├── infra/
│   │   ├── api/              # Controladores REST
│   │   └── database/         # Repositórios
│   ├── internal_error/       # Erros internos
│   └── usecase/              # Casos de uso
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```

## ⚙️ Configuração

### Variáveis de Ambiente

Edite o arquivo `cmd/auction/.env`:

```env
# MongoDB Configuration
MONGODB_URL=mongodb://mongodb:27017
MONGODB_DB=auctions

# Auction Configuration
# Duration format: use Go duration format (e.g., "1h", "30m", "5m30s")
# Default: 5m (5 minutes) if not set
AUCTION_DURATION=5m

# Bid Configuration
# Interval format: use Go duration format (e.g., "1h", "30m", "5m30s")
AUCTION_INTERVAL=5m
```

### Formato de Duração

O formato de duração segue o padrão do Go:
- `1h` = 1 hora
- `30m` = 30 minutos
- `5m30s` = 5 minutos e 30 segundos
- `1h30m` = 1 hora e 30 minutos

## 🐳 Como Executar com Docker

### Pré-requisitos

- Docker
- Docker Compose

### Executar a Aplicação

1. Clone o repositório:
```bash
git clone <url-do-repositorio>
cd go-expert-desafio-leilao
```

2. Certifique-se de que o arquivo `.env` está configurado:
```bash
ls cmd/auction/.env
```

3. Inicie a aplicação com Docker Compose:
```bash
docker-compose up --build
```

A aplicação estará disponível em: `http://localhost:8080`

### Parar a Aplicação

```bash
docker-compose down
```

### Limpar Volumes (Limpar banco de dados)

```bash
docker-compose down -v
```

## 🖥️ Como Executar em Ambiente de Desenvolvimento

### Pré-requisitos

- Go 1.20+
- MongoDB instalado e rodando localmente

### Passos

1. Clone o repositório:
```bash
git clone <url-do-repositorio>
cd go-expert-desafio-leilao
```

2. Configure as variáveis de ambiente:
```bash
cp cmd/auction/.env.example cmd/auction/.env
# Edite cmd/auction/.env para apontar para seu MongoDB local
```

Para desenvolvimento local, altere no `.env`:
```env
MONGODB_URL=mongodb://localhost:27017
```

3. Instale as dependências:
```bash
go mod download
```

4. Execute a aplicação:
```bash
go run cmd/auction/main.go
```

## 🧪 Executar Testes

### Executar todos os testes

```bash
go test ./...
```

### Executar testes com verbose

```bash
go test -v ./...
```

### Executar testes específicos do fechamento automático

```bash
go test -v ./internal/infra/database/auction/
```

### Executar testes com coverage

```bash
go test -cover ./...
```

### Os testes incluem:

1. **TestAutoCloseAuction**: Valida que um único leilão é fechado automaticamente após o tempo configurado
2. **TestAutoCloseMultipleAuctions**: Valida que múltiplos leilões são fechados simultaneamente
3. **TestGetAuctionDuration**: Valida o parsing da variável de ambiente `AUCTION_DURATION`

## 📡 API Endpoints

### Auctions

- **POST** `/auction` - Criar novo leilão
- **GET** `/auction` - Listar leilões
- **GET** `/auction/:auctionId` - Buscar leilão por ID
- **GET** `/auction/winner/:auctionId` - Buscar lance vencedor

### Bids

- **POST** `/bid` - Criar novo lance
- **GET** `/bid/:auctionId` - Buscar lances de um leilão

### Users

- **GET** `/user/:userId` - Buscar usuário por ID

## 📝 Exemplos de Uso

### Criar um Leilão

```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Notebook Dell",
    "category": "Eletrônicos",
    "description": "Notebook Dell Inspiron 15, i7, 16GB RAM",
    "condition": 1
  }'
```

**Resposta:**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000"
}
```

### Criar um Lance

```bash
curl -X POST http://localhost:8080/bid \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "auction_id": "123e4567-e89b-12d3-a456-426614174000",
    "amount": 2500.00
  }'
```

### Buscar Leilão

```bash
curl http://localhost:8080/auction/123e4567-e89b-12d3-a456-426614174000
```

### Buscar Lance Vencedor

```bash
curl http://localhost:8080/auction/winner/123e4567-e89b-12d3-a456-426614174000
```

## 🏗️ Detalhes de Implementação

### Gerenciamento de Concorrência

O sistema utiliza **goroutines** para gerenciar o fechamento automático de múltiplos leilões simultaneamente:

```go
// Inicia goroutine para fechar automaticamente o leilão
go ar.autoCloseAuction(auctionEntity.Id, auctionEntity.Timestamp)
```

### Validação de Lances

O sistema valida automaticamente se um leilão está fechado antes de aceitar novos lances, utilizando:

1. **Cache em memória** com maps protegidos por `sync.Mutex`
2. **Verificação de tempo** comparando com `AUCTION_INTERVAL`
3. **Consulta ao banco** quando necessário

### Tratamento de Erros

O sistema possui tratamento robusto de erros:
- Valores padrão quando variáveis de ambiente não estão configuradas
- Logs detalhados de todas as operações
- Retorno de erros estruturados para a API

## 🔍 Verificação do Fechamento Automático

Para verificar se o fechamento automático está funcionando:

1. Configure `AUCTION_DURATION=30s` no `.env` para testes rápidos
2. Crie um leilão
3. Observe os logs:
```
Auction <id> will be automatically closed in 30s
...
Auction <id> was automatically closed
```
4. Após 30 segundos, consulte o leilão e verifique que o status é `Completed`

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto é parte do desafio Go Expert da Full Cycle.

## 👥 Autor

Desenvolvido como parte do desafio do curso Go Expert.

## 📚 Referências

- [Go Expert - Full Cycle](https://fullcycle.com.br/)
- [Repositório Original](https://github.com/devfullcycle/labs-auction-goexpert)
- [Documentação Go - Goroutines](https://go.dev/tour/concurrency/1)
- [MongoDB Go Driver](https://pkg.go.dev/go.mongodb.org/mongo-driver)

