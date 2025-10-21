# 🐳 Guia Docker - Incident Commander

## 📦 O que foi configurado?

### 1. **Dockerfile - Backend (Go)**
- Build multi-stage para otimizar tamanho da imagem
- Compila o aplicativo Go
- Copia migrations e configurações
- Expõe porta 8080

### 2. **Dockerfile - Frontend (React)**
- Build multi-stage com Node.js
- Compila aplicação React com Vite
- Serve com Nginx otimizado
- Configuração de cache e gzip

### 3. **docker-compose.yml**
- **PostgreSQL 16**: Banco de dados
- **Backend Go**: API REST
- **Frontend React**: Interface web
- Rede compartilhada entre serviços
- Health checks configurados

### 4. **Seeds Automáticos**
- Script em Go que popula o banco
- Cria 2 usuários (admin e user)
- Cria 2 contas (BLIP Technologies e Acme Corp)
- Cria 5 incidentes de exemplo
- Exibe credenciais ao final

## 🚀 Como Usar

### Opção 1: Make (Recomendado)
```bash
make up
```

### Opção 2: Script de Inicialização
```bash
./start.sh
```

### Opção 3: Docker Compose Direto
```bash
docker-compose up -d
```

## 📊 Arquitetura

```
┌─────────────────────────────────────────────────────────┐
│                                                          │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────┐ │
│  │   Frontend   │───▶│   Backend    │───▶│   DB     │ │
│  │   (Nginx)    │    │   (Go)       │    │ (Postgres)│ │
│  │   Port 3000  │    │   Port 8080  │    │ Port 5432│ │
│  └──────────────┘    └──────────────┘    └──────────┘ │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

## 🔧 Configurações

### Portas
- **3000**: Frontend (React)
- **8080**: Backend (Go API)
- **5432**: PostgreSQL

### Volumes
- `postgres_data`: Dados persistentes do PostgreSQL
- `./backend-go/migrations`: Migrations do banco

### Rede
- `incident_commander_network`: Rede bridge compartilhada

## 🌱 Seeds

### O que é criado?

1. **Usuários**:
   - Admin: `admin@incident.com` / `admin123`
   - User: `user@incident.com` / `user123`

2. **Contas**:
   - BLIP Technologies
   - Acme Corp

3. **Incidentes** (5 exemplos):
   - Sistema de autenticação com falha
   - Performance degradada no dashboard
   - Email não está sendo enviado
   - Erro ao exportar relatórios
   - Timeout em requisições API

### Executar Seeds Manualmente

```bash
make seed
```

## 📝 Comandos Úteis

### Ver Logs
```bash
# Todos os serviços
make logs

# Apenas backend
make logs-backend

# Apenas frontend
make logs-frontend

# Apenas banco
make logs-db
```

### Gerenciar Containers
```bash
# Status
make status

# Parar
make down

# Reiniciar
make restart

# Rebuild
make build
```

### Shell nos Containers
```bash
# Backend
make shell-backend

# Banco de dados
make shell-db
```

### Limpar
```bash
# Remove containers e volumes
make clean
```

## 🔍 Troubleshooting

### Problema: Porta já em uso

```bash
# Verificar o que está usando a porta
lsof -i :3000
lsof -i :8080
lsof -i :5432

# Parar o serviço ou mudar a porta no docker-compose.yml
```

### Problema: Containers não iniciam

```bash
# Ver logs
make logs

# Rebuild completo
make clean
make build
make up
```

### Problema: Seeds não executam

```bash
# Verificar se o banco está pronto
docker ps | grep postgres

# Executar seeds manualmente
make seed
```

### Problema: Frontend não conecta no backend

```bash
# Verificar se o backend está rodando
curl http://localhost:8080/health

# Ver logs do backend
make logs-backend
```

## 🎯 Workflow de Desenvolvimento

### Desenvolvimento Local

```bash
# 1. Sobe apenas o banco
docker-compose up -d postgres

# 2. Roda o backend localmente
cd backend-go
go run cmd/main.go

# 3. Roda o frontend localmente
cd frontend
npm run dev
```

### Desenvolvimento com Docker

```bash
# 1. Sobe tudo
make up

# 2. Faz alterações no código

# 3. Rebuild apenas o serviço alterado
docker-compose build backend
docker-compose up -d backend
```

## 📦 Build de Produção

### Backend
```bash
docker build -t incident-commander-backend ./backend-go
```

### Frontend
```bash
docker build -t incident-commander-frontend ./frontend
```

## 🔐 Segurança

### Variáveis de Ambiente

**Desenvolvimento** (docker-compose.yml):
```yaml
JWT_SECRET: "my-super-secret-jwt-key-change-in-production-min-32-chars"
AES_KEY: "12345678901234567890123456789012"
```

**Produção** (use .env):
```bash
JWT_SECRET=<seu-secret-aqui>
AES_KEY=<sua-chave-aqui>
DB_PASSWORD=<senha-forte>
```

### Recomendações
- ✅ Use senhas fortes em produção
- ✅ Mude o JWT_SECRET
- ✅ Use HTTPS em produção
- ✅ Configure CORS adequadamente
- ✅ Use variáveis de ambiente para secrets

## 📈 Performance

### Otimizações Implementadas

1. **Multi-stage builds**: Imagens menores
2. **Nginx caching**: Assets estáticos cacheados
3. **Gzip compression**: Redução de tráfego
4. **Health checks**: Monitoramento automático
5. **Volume persistence**: Dados não são perdidos

### Monitoramento

```bash
# Ver uso de recursos
docker stats

# Ver logs em tempo real
make logs
```

## 🎓 Aprenda Mais

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Go Documentation](https://golang.org/doc/)
- [React Documentation](https://react.dev/)

---

**Desenvolvido com ❤️ usando Docker**

