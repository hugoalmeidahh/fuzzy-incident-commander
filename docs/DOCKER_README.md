# 🐳 Docker Setup - Incident Commander

Este guia explica como usar Docker para executar o Incident Commander de forma rápida e fácil.

## 📋 Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) instalado
- [Docker Compose](https://docs.docker.com/compose/install/) instalado
- 4GB de RAM disponível (recomendado)

## 🚀 Início Rápido

### 1. Setup Completo (Recomendado)

Execute o comando abaixo para fazer o setup completo do projeto:

```bash
make setup
```

Este comando irá:
- ✅ Build de todos os containers
- ✅ Subir os containers (PostgreSQL, Backend, Frontend)
- ✅ Executar as migrations do banco de dados
- ✅ Popular o banco com dados de exemplo (seeds)
- ✅ Mostrar as credenciais de acesso

### 2. Acessar a Aplicação

Após o setup, acesse:

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Docs (Swagger)**: http://localhost:8080/swagger/index.html

### 3. Credenciais de Acesso

```
Admin:
  Email: admin@incident.com
  Senha: admin123

Usuário Comum:
  Email: user@incident.com
  Senha: user123
```

## 🛠️ Comandos Disponíveis

### Gerenciamento de Containers

```bash
# Sobe todos os containers
make up

# Para todos os containers
make down

# Reinicia todos os containers
make restart

# Lista todos os containers
make ps
```

### Logs

```bash
# Mostra logs de todos os containers
make logs

# Mostra logs apenas do backend
make logs-backend

# Mostra logs apenas do frontend
make logs-frontend

# Mostra logs apenas do banco de dados
make logs-db
```

### Build e Seed

```bash
# Rebuild de todos os containers
make build

# Executa o seed do banco de dados
make seed

# Remove tudo (containers, volumes, redes)
make clean
```

### Ajuda

```bash
# Mostra todos os comandos disponíveis
make help
```

## 📦 Estrutura dos Containers

### PostgreSQL (porta 5432)
- **Imagem**: `postgres:16-alpine`
- **Volume**: `incident_commander_postgres_data`
- **Health Check**: Configurado para verificar se o banco está pronto

### Backend Go (porta 8080)
- **Imagem**: Build customizado do backend
- **Dependências**: PostgreSQL (aguarda health check)
- **Swagger Docs**: Gerados automaticamente no build
- **Health Check**: `/health` endpoint

### Frontend React (porta 3000)
- **Imagem**: Build customizado do frontend (Nginx)
- **Dependências**: Backend (aguarda start)
- **Servidor**: Nginx Alpine

## 🔧 Configuração

### Variáveis de Ambiente

As variáveis de ambiente estão configuradas no `docker-compose.yml`:

```yaml
DB_HOST: postgres
DB_PORT: 5432
DB_USER: postgres
DB_PASSWORD: postgres
DB_NAME: incident_commander
JWT_SECRET: my-super-secret-jwt-key-change-in-production-min-32-chars
AES_KEY: 12345678901234567890123456789012
BASIC_AUTH_USER: admin
BASIC_AUTH_PASSWORD: admin123
```

### Alterar Portas

Para alterar as portas, edite o `docker-compose.yml`:

```yaml
services:
  backend:
    ports:
      - "8080:8080"  # Altere a porta da esquerda

  frontend:
    ports:
      - "3000:80"  # Altere a porta da esquerda

  postgres:
    ports:
      - "5432:5432"  # Altere a porta da esquerda
```

## 🐛 Troubleshooting

### Containers não iniciam

```bash
# Verifique os logs
make logs

# Verifique se as portas estão disponíveis
lsof -i :8080
lsof -i :3000
lsof -i :5432
```

### Banco de dados não conecta

```bash
# Verifique se o PostgreSQL está rodando
docker-compose ps postgres

# Verifique os logs do PostgreSQL
make logs-db

# Reinicie o backend
docker-compose restart backend
```

### Frontend não carrega

```bash
# Verifique se o frontend está rodando
docker-compose ps frontend

# Verifique os logs do frontend
make logs-frontend

# Rebuild do frontend
docker-compose build frontend
docker-compose up -d frontend
```

### Erro ao executar seeds

```bash
# Verifique se o banco está pronto
docker-compose ps postgres

# Execute as migrations manualmente
docker-compose exec -T postgres psql -U postgres -d incident_commander < backend-go/migrations/001_create_users_table.up.sql

# Execute o seed novamente
make seed
```

### Limpar tudo e recomeçar

```bash
# Remove tudo
make clean

# Setup completo novamente
make setup
```

## 🔄 Fluxo de Desenvolvimento

### Desenvolvimento Local

Para desenvolvimento local sem Docker:

```bash
# Backend
cd backend-go
go run cmd/main.go

# Frontend
cd frontend
npm install
npm run dev
```

### Desenvolvimento com Docker

```bash
# 1. Faça suas alterações no código

# 2. Rebuild do container específico
docker-compose build backend  # ou frontend

# 3. Reinicie o container
docker-compose up -d backend  # ou frontend

# 4. Verifique os logs
make logs-backend  # ou logs-frontend
```

## 📊 Monitoramento

### Verificar Status dos Containers

```bash
docker-compose ps
```

### Verificar Uso de Recursos

```bash
docker stats
```

### Verificar Volumes

```bash
docker volume ls
```

### Verificar Redes

```bash
docker network ls
```

## 🔒 Segurança

### Produção

⚠️ **IMPORTANTE**: Antes de usar em produção:

1. Altere todas as senhas padrão
2. Use variáveis de ambiente seguras
3. Configure HTTPS
4. Use secrets do Docker ou gerenciador de secrets
5. Configure firewall
6. Use banco de dados gerenciado (RDS, Cloud SQL, etc.)

### Exemplo de Configuração Segura

```yaml
# docker-compose.prod.yml
services:
  backend:
    environment:
      JWT_SECRET: ${JWT_SECRET}  # Variável de ambiente
      AES_KEY: ${AES_KEY}  # Variável de ambiente
      DB_PASSWORD: ${DB_PASSWORD}  # Variável de ambiente
```

## 📚 Recursos Adicionais

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Go Documentation](https://golang.org/doc/)
- [React Documentation](https://react.dev/)

## 🤝 Suporte

Se você encontrar problemas:

1. Verifique os logs: `make logs`
2. Verifique a documentação acima
3. Abra uma issue no repositório

## 📝 Notas

- O banco de dados persiste dados em um volume Docker
- Para limpar completamente os dados, use `make clean`
- Os logs são mantidos enquanto os containers estão rodando
- O backend gera automaticamente a documentação Swagger no build

---

**Desenvolvido com ❤️ pela equipe Incident Commander**

