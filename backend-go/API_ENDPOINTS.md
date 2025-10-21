# Incident Commander - API Endpoints

## 📡 Endpoints Disponíveis

### Endpoints Globais
#### GET /
Informações gerais da API

**Response:**
```json
{
  "message": "Incident Commander API",
  "version": "1.0.0"
}
```

**Exemplo:**
```bash
curl http://localhost:8080/
```

---

#### GET /health
Healthcheck da aplicação - retorna 200 OK

**Response:**
```
OK
```

**Status Code:** 200

**Exemplo:**
```bash
curl http://localhost:8080/health
```

---

### Endpoints da API v1

#### GET /api/v1
Informações da API v1

**Response:**
```json
{
  "message": "Incident Commander API v1",
  "endpoints": [
    "/health",
    "/api/v1"
  ]
}
```

**Exemplo:**
```bash
curl http://localhost:8080/api/v1/
```

---

## 🔧 Configuração do Servidor

Por padrão, o servidor roda na porta `8080` e pode ser configurado através das variáveis de ambiente:

- `SERVER_PORT` - Porta do servidor (padrão: 8080)
- `SERVER_HOST` - Host do servidor (padrão: 0.0.0.0)

## 🚀 Como Testar

1. Inicie o servidor:
```bash
make run
```

2. Teste os endpoints:
```bash
# Healthcheck
curl http://localhost:8080/health

# Root
curl http://localhost:8080/

# API v1
curl http://localhost:8080/api/v1/
```

## 📝 Próximos Endpoints

Os seguintes endpoints serão implementados nas próximas fases:

### Auth
- `POST /api/v1/auth/login` - Login de usuário
- `POST /api/v1/auth/register` - Registro de usuário

### Accounts
- `POST /api/v1/accounts` - Criar conta
- `GET /api/v1/accounts/:id` - Obter conta por ID
- `PUT /api/v1/accounts/:id` - Atualizar conta
- `DELETE /api/v1/accounts/:id` - Deletar conta

### Users
- `POST /api/v1/users` - Criar usuário
- `GET /api/v1/users` - Listar usuários
- `GET /api/v1/users/:id` - Obter usuário por ID
- `PUT /api/v1/users/:id` - Atualizar usuário
- `DELETE /api/v1/users/:id` - Deletar usuário

### Incidents
- `POST /api/v1/incidents` - Criar incidente
- `GET /api/v1/incidents` - Listar incidentes (com paginação)
- `GET /api/v1/incidents/:id` - Obter incidente por ID
- `PUT /api/v1/incidents/:id` - Atualizar incidente
- `PATCH /api/v1/incidents/:id/status` - Atualizar status do incidente
- `DELETE /api/v1/incidents/:id` - Deletar incidente (soft delete)

### Incident Comments
- `POST /api/v1/incidents/:id/comments` - Adicionar comentário
- `GET /api/v1/incidents/:id/comments` - Listar comentários
- `PUT /api/v1/incidents/:id/comments/:commentId` - Atualizar comentário
- `DELETE /api/v1/incidents/:id/comments/:commentId` - Deletar comentário

### Audit
- `GET /api/v1/audit` - Listar logs de auditoria
- `GET /api/v1/audit/:id` - Obter log de auditoria por ID

