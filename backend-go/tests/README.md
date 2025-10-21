# Testes de Integração E2E - Incident Commander

Este diretório contém testes de integração end-to-end (E2E) para todos os módulos da API.

## 📋 Estrutura

```
tests/
├── README.md                      # Este arquivo
├── helpers.go                     # Helpers de teste
└── modules/
    ├── auth-handlers.test.go      # Testes de autenticação
    ├── user-handlers.test.go      # Testes de usuários
    ├── account-handlers.test.go   # Testes de contas
    ├── incident-handlers.test.go  # Testes de incidentes
    └── comment-handlers.test.go   # Testes de comentários
```

## 🚀 Como Executar os Testes

### 1. Iniciar a Aplicação

Os testes fazem requisições HTTP reais para a aplicação, então ela precisa estar rodando:

```bash
# Terminal 1 - Iniciar aplicação
cd /Users/hugo/blip/incident_commander/backend-go
make run
```

### 2. Executar os Testes

```bash
# Terminal 2 - Executar todos os testes
cd /Users/hugo/blip/incident_commander/backend-go
go test -v ./tests/modules/...

# Executar testes de um módulo específico
go test -v ./tests/modules/ -run TestAuth

# Executar um teste específico
go test -v ./tests/modules/ -run TestAuth_Register
```

## 📝 O que é Testado

### Auth Handlers (`auth-handlers.test.go`)
- ✅ Registro de usuário com dados válidos
- ✅ Registro com email inválido
- ✅ Registro com senha fraca
- ✅ Registro com tentativa de XSS
- ✅ Registro com tentativa de SQL Injection
- ✅ Login com credenciais válidas
- ✅ Login com credenciais inválidas
- ✅ Security headers
- ✅ Fluxo completo de registro e login
- ✅ Logins concorrentes
- ✅ Email duplicado

### User Handlers (`user-handlers.test.go`)
- ✅ Obter usuário atual (GET /users/me)
- ✅ Listar todos os usuários
- ✅ Obter usuário por ID
- ✅ Atualizar usuário
- ✅ Deletar usuário
- ✅ Autorização de usuários
- ✅ Security headers

### Account Handlers (`account-handlers.test.go`)
- ✅ Listar contas
- ✅ Obter conta por ID
- ✅ Atualizar conta
- ✅ Deletar conta
- ✅ Adicionar membro
- ✅ Listar membros
- ✅ Atualizar role do membro
- ✅ Remover membro
- ✅ Security headers

### Incident Handlers (`incident-handlers.test.go`)
- ✅ Criar incidente
- ✅ Listar incidentes
- ✅ Obter incidente por ID
- ✅ Atualizar incidente
- ✅ Deletar incidente
- ✅ Atualizar status do incidente
- ✅ Fluxo completo de CRUD
- ✅ Security headers

### Comment Handlers (`comment-handlers.test.go`)
- ✅ Criar comentário
- ✅ Listar comentários
- ✅ Obter comentário por ID
- ✅ Atualizar comentário
- ✅ Deletar comentário
- ✅ Múltiplos comentários
- ✅ Fluxo completo de CRUD
- ✅ Security headers

## 🛡️ Testes de Segurança

Todos os testes incluem verificações de segurança:

- ✅ **Input Validation** - Validação de dados de entrada
- ✅ **XSS Prevention** - Prevenção de Cross-Site Scripting
- ✅ **SQL Injection Prevention** - Prevenção de SQL Injection
- ✅ **Security Headers** - Verificação de headers de segurança
- ✅ **Authorization** - Verificação de autorização

## 🔧 Helpers Disponíveis

### TestApp
```go
app := tests.SetupTestApp(t)
defer app.Cleanup()
```

### MakeRequest
```go
rr := app.MakeRequest("POST", "/api/v1/auth/register", body, headers)
```

### AssertJSONResponse
```go
response := tests.AssertJSONResponse(t, rr, http.StatusOK)
```

### AssertErrorResponse
```go
tests.AssertErrorResponse(t, rr, http.StatusBadRequest, "validation_error")
```

### AssertSecurityHeaders
```go
tests.AssertSecurityHeaders(t, rr)
```

### RegisterUser
```go
response := app.RegisterUser(t, "user@example.com", "password", "Name")
```

### LoginUser
```go
token := app.LoginUser(t, "user@example.com", "password")
```

### CreateTestUser
```go
token, email := app.CreateTestUser(t)
```

### GetAuthHeaders
```go
headers := tests.GetAuthHeaders(token)
```

## 📊 Exemplo de Saída

```
=== RUN   TestAuth_Register
=== RUN   TestAuth_Register/Register_with_valid_data
--- PASS: TestAuth_Register (0.01s)
    --- PASS: TestAuth_Register/Register_with_valid_data (0.01s)
=== RUN   TestAuth_Register/Register_with_invalid_email
--- PASS: TestAuth_Register (0.01s)
    --- PASS: TestAuth_Register/Register_with_invalid_email (0.01s)
...
PASS
ok      incident-commander/tests/modules    0.123s
```

## 🐛 Troubleshooting

### Erro: "connection refused"
**Solução:** Certifique-se de que a aplicação está rodando na porta 8080.

### Erro: "database connection failed"
**Solução:** Certifique-se de que o PostgreSQL está rodando via Docker.

### Erro: "test timeout"
**Solução:** Aumente o timeout dos testes ou verifique se a aplicação está respondendo.

## 📚 Próximos Passos

- [ ] Adicionar testes de performance
- [ ] Adicionar testes de carga
- [ ] Adicionar testes de integração com serviços externos
- [ ] Implementar CI/CD com testes automatizados

## 🎯 Boas Práticas

1. **Sempre limpe os dados de teste** - Use `defer app.Cleanup()`
2. **Use nomes descritivos** - `TestAuth_Register` é melhor que `Test1`
3. **Teste casos de sucesso e falha** - Cubra todos os cenários
4. **Verifique security headers** - Sempre teste segurança
5. **Use helpers** - Reutilize funções de teste

---

**Última atualização:** 20 de Janeiro de 2025  
**Responsável:** Time de Qualidade

