# 🎯 Incident Commander

Sistema de gerenciamento de incidentes desenvolvido com **React** (Frontend) e **Go** (Backend).

## 🚀 Início Rápido

### Pré-requisitos

- Docker e Docker Compose instalados
- Make (opcional, mas recomendado)

### 🐳 Executar com Docker (Recomendado)

```bash
# Sobe todos os serviços automaticamente
make up

# Ou usando docker-compose diretamente
docker-compose up -d
```

**Isso irá:**
1. ✅ Subir o banco de dados PostgreSQL
2. ✅ Subir o backend Go
3. ✅ Subir o frontend React
4. ✅ Executar migrations
5. ✅ Popular o banco com dados de exemplo (seeds)

### 📧 Credenciais de Acesso

Após a primeira execução, você verá as credenciais exibidas no terminal:

```
👤 ADMINISTRADOR:
   Email:    admin@incident.com
   Senha:    admin123

👤 USUÁRIO COMUM:
   Email:    user@incident.com
   Senha:    user123
```

### 🌐 URLs de Acesso

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Docs (Swagger)**: http://localhost:8080/swagger/index.html

## 📋 Comandos Disponíveis

```bash
# Ver todos os comandos disponíveis
make help

# Sobe todos os containers
make up

# Para todos os containers
make down

# Reinicia todos os containers
make restart

# Ver logs de todos os containers
make logs

# Ver logs apenas do backend
make logs-backend

# Ver logs apenas do frontend
make logs-frontend

# Executar seeds novamente
make seed

# Rebuildar containers
make build

# Limpar tudo (containers e volumes)
make clean

# Ver status dos containers
make status

# Abrir shell no backend
make shell-backend

# Abrir shell no banco de dados
make shell-db
```

## 🏗️ Estrutura do Projeto

```
incident_commander/
├── backend-go/          # Backend em Go
│   ├── cmd/            # Entry points
│   ├── internal/       # Lógica de negócio
│   ├── pkg/            # Pacotes compartilhados
│   ├── migrations/     # Migrations do banco
│   └── scripts/        # Scripts utilitários
│
├── frontend/           # Frontend em React
│   ├── src/
│   │   ├── components/ # Componentes reutilizáveis
│   │   ├── pages/      # Páginas da aplicação
│   │   ├── hooks/      # Custom hooks
│   │   ├── utils/      # Utilitários
│   │   └── constants/  # Constantes
│   └── public/         # Arquivos estáticos
│
└── docker-compose.yml  # Configuração Docker
```

## 🛠️ Desenvolvimento

### Backend (Go)

```bash
# Entrar no container do backend
make shell-backend

# Executar migrations
cd /app
./migrations/run-migrations.sh

# Executar seeds
go run scripts/seed.go

# Executar testes
go test ./...
```

### Frontend (React)

```bash
# Entrar no container do frontend
docker exec -it incident_commander_frontend sh

# Instalar dependências (se necessário)
npm install

# Build
npm run build

# Desenvolvimento (se rodando localmente)
npm run dev
```

## 🗄️ Banco de Dados

### Conectar ao PostgreSQL

```bash
# Via shell
make shell-db

# Via Docker
docker exec -it incident_commander_db psql -U postgres -d incident_commander
```

### Credenciais do Banco

- **Host**: localhost
- **Port**: 5432
- **Database**: incident_commander
- **User**: postgres
- **Password**: postgres

## 🔧 Configuração

### Variáveis de Ambiente (Backend)

As variáveis de ambiente são configuradas no `docker-compose.yml`:

```yaml
environment:
  - DB_HOST=postgres
  - DB_PORT=5432
  - DB_USER=postgres
  - DB_PASSWORD=postgres
  - DB_NAME=incident_commander
  - JWT_SECRET=my-super-secret-jwt-key-change-in-production-min-32-chars
  - AES_KEY=12345678901234567890123456789012
```

### Configuração do Frontend

O frontend está configurado para se conectar ao backend em `http://localhost:8080`.

## 📦 Tecnologias

### Backend
- **Go 1.24** - Linguagem principal
- **PostgreSQL 16** - Banco de dados
- **Chi Router** - HTTP router
- **JWT** - Autenticação
- **Swagger** - Documentação da API

### Frontend
- **React 19** - Framework UI
- **TypeScript** - Tipagem estática
- **Vite** - Build tool
- **React Router** - Roteamento
- **Redux Toolkit** - Gerenciamento de estado
- **BLIP Design System** - Componentes UI
- **Sass** - Estilização

## 🧪 Testes

### Setup

Siga a documentação em START_HERE.md

## 📝 API Endpoints

Documentação completa da API disponível em:
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **Swagger JSON**: http://localhost:8080/swagger/doc.json

### Principais Endpoints

- `POST /api/v1/auth/login` - Login
- `GET /api/v1/incidents` - Listar incidentes
- `POST /api/v1/incidents` - Criar incidente
- `GET /api/v1/incidents/:id` - Detalhes do incidente
- `PUT /api/v1/incidents/:id` - Atualizar incidente
- `POST /api/v1/incidents/:id/comments` - Adicionar comentário

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📚 Documentação

Para mais informações sobre padrões e convenções, consulte a pasta `documents-and-patterns-code/`.

## 📄 Licença

Este projeto está sob a licença MIT.

## 👥 Autores

- **Hugo Almeida** - *Mestre Desenvolvedor*

## 🙏 Agradecimentos

- BLIP Design System
- Comunidade Go
- Comunidade React

---

**Desenvolvido com ❤️ usando React e Go**

