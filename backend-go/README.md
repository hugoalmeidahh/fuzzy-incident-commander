# Incident Commander - Backend

Sistema de gerenciamento de incidentes desenvolvido em Go.

## 🚀 Stack

- **Golang** 1.21
- **Chi** - Framework web
- **Sqlx** - Database communications
- **PostgreSQL** - Banco de dados
- **JWT** - Autenticação
- **Zerolog** - Logging estruturado

## 📁 Estrutura do Projeto

```
backend-go/
├── cmd/                    # Código da aplicação
│   ├── main.go            # Ponto de entrada (package main)
│   ├── app.go             # Configuração da aplicação
│   ├── router.go          # Configuração de rotas
│   └── server.go          # Servidor HTTP
├── internal/              # Código interno
│   └── modules/          # Módulos de negócio
│       ├── auth/         # Autenticação
│       ├── account/      # Contas
│       ├── user/         # Usuários
│       ├── incident/     # Incidentes
│       ├── incident_comment/  # Comentários
│       └── audit/        # Auditoria
├── pkg/                   # Código reutilizável
│   ├── config/           # Configurações
│   ├── database/         # Banco de dados
│   ├── middleware/       # Middlewares
│   ├── errors/           # Erros personalizados
│   └── helpers/          # Funções auxiliares
└── providers/            # Integrações externas
```

## 🛠️ Instalação

### Opção 1: Setup Automático (Recomendado)

Execute o script de setup:
```bash
./scripts/setup.sh
```

### Opção 2: Setup Manual

1. Clone o repositório:
```bash
git clone <repository-url>
cd backend-go
```

2. Instale as dependências:
```bash
make deps
```

3. Configure as variáveis de ambiente:
```bash
cp env.example .env
# Edite o arquivo .env com suas configurações
```

4. Execute a aplicação:
```bash
make run
# ou
go run ./cmd
```

## 🎯 Comandos Disponíveis

- `make run` - Executa a aplicação
- `make build` - Compila a aplicação
- `make test` - Executa os testes
- `make clean` - Limpa os artefatos de build
- `make deps` - Baixa as dependências
- `make tidy` - Executa go mod tidy
- `make fmt` - Formata o código
- `make vet` - Verifica o código

## 📡 Endpoints

### Globais
- `GET /` - Informações da API
- `GET /health` - Healthcheck (retorna 200 OK)

### API v1

#### Auth (Público)
- `POST /api/v1/auth/login` - Login de usuário
- `POST /api/v1/auth/register` - Registro de usuário (cria user + account automaticamente)

#### Users (Protegido - JWT)
- `POST /api/v1/users` - Criar usuário
- `GET /api/v1/users` - Listar usuários (com paginação)
- `GET /api/v1/users/{id}` - Buscar usuário por ID
- `PATCH /api/v1/users/{id}` - Atualizar usuário parcialmente
- `PUT /api/v1/users/{id}` - Atualizar usuário completamente
- `DELETE /api/v1/users/{id}` - Deletar usuário (soft delete)

#### Accounts (Protegido - JWT)
- `POST /api/v1/accounts` - Criar conta/workspace
- `GET /api/v1/accounts` - Listar contas do usuário logado (com paginação)
- `GET /api/v1/accounts/{id}` - Buscar conta por ID
- `PATCH /api/v1/accounts/{id}` - Atualizar conta parcialmente
- `PUT /api/v1/accounts/{id}` - Atualizar conta completamente
- `DELETE /api/v1/accounts/{id}` - Deletar conta (soft delete, só owner)

## 🔧 Configuração

As configurações são gerenciadas através do arquivo `config.yaml` usando **Viper**. Variáveis de ambiente podem ser usadas como override.

### Configurações Principais

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  environment: "development"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "postgres"
  name: "incident_commander"
  sslmode: "disable"

jwt:
  secret: "chave-secreta-jwt-min-32-caracteres"
  aes_key: "12345678901234567890123456789012"  # Exatamente 32 bytes

basic_auth:
  user: "admin"
  password: "admin123"
```

**Importante**: 
- `JWT_SECRET` deve ter pelo menos 32 caracteres
- `AES_KEY` deve ter exatamente 32 caracteres (256 bits)

## 📝 Desenvolvimento

### 1. Iniciar o banco de dados:
```bash
docker-compose up -d
```

### 2. Rodar as migrations:
```bash
./scripts/run-migrations-docker.sh
```

### 3. Executar em modo desenvolvimento:
```bash
make run
# ou
go run ./cmd
```

### 4. Executar testes:
```bash
make test
# ou
go test ./...
```

### 5. Build:
```bash
make build
# ou
go build -o bin/incident-commander ./cmd
```

## 📚 Documentação

Para mais informações sobre padrões e convenções, consulte a pasta `documents-and-patterns-code/`.

## 📄 Licença

Este projeto é privado e confidencial.

