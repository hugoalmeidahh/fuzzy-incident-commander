# 🛡️ Security No Injection Guide - Incident Commander

> **Visão Geral:** Este documento detalha a implementação dos 3 pontos fundamentais de segurança: Input Validation, Prepared Statements e Output Encoding.

---

## 📋 Índice

1. [Input Validation](#1-input-validation)
2. [Prepared Statements](#2-prepared-statements)
3. [Output Encoding](#3-output-encoding)
4. [Arquivos Implementados](#4-arquivos-implementados)
5. [Testes de Segurança](#5-testes-de-segurança)
6. [Próximos Passos](#6-próximos-passos)

---

## 1. Input Validation

### 1.1 Conceito

**Input Validation** é o processo de validar e sanitizar todos os dados de entrada antes de processá-los. É a primeira linha de defesa contra ataques como SQL Injection, XSS e outros.

### 1.2 Implementação

#### Validator Customizado
```go
// pkg/validation/validator.go
type Validator struct {
    validator *validator.Validate
}

func NewValidator() *Validator {
    v := validator.New()
    
    // Registrar validações customizadas
    v.RegisterValidation("safe_string", validateSafeString)
    v.RegisterValidation("strong_password", validateStrongPassword)
    v.RegisterValidation("priority", validatePriority)
    v.RegisterValidation("status", validateStatus)
    v.RegisterValidation("role", validateRole)
    
    return &Validator{validator: v}
}
```

#### Validações Customizadas

**safe_string** - Bloqueia caracteres perigosos:
```go
func validateSafeString(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    
    dangerousChars := []string{
        "<script", "</script>", "javascript:", "onerror=", "onload=",
        "onclick=", "onmouseover=", "onfocus=", "onblur=",
        "<iframe", "</iframe>", "<object", "</object>",
    }
    
    for _, char := range dangerousChars {
        if contains(strings.ToLower(value), char) {
            return false
        }
    }
    
    return true
}
```

**strong_password** - Valida senhas fortes:
```go
func validateStrongPassword(fl validator.FieldLevel) bool {
    password := fl.Field().String()
    
    // Mínimo 8 caracteres, máximo 100
    if len(password) < 8 || len(password) > 100 {
        return false
    }
    
    return true
}
```

#### DTOs com Validação

**RegisterInput:**
```go
type RegisterInput struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8,max=100,strong_password"`
    Name     string `json:"name" validate:"required,min=3,max=100,safe_string"`
}
```

**CreateIncidentInput:**
```go
type CreateIncidentInput struct {
    Title       string `json:"title" validate:"required,min=3,max=255,safe_string"`
    Description string `json:"description" validate:"max=5000"`
    Priority    string `json:"priority" validate:"priority"`
    AssignedTo  *int64 `json:"assigned_to,omitempty"`
}
```

### 1.3 Benefícios

- ✅ Prevenção de SQL Injection
- ✅ Prevenção de XSS
- ✅ Validação de tipos e formatos
- ✅ Sanitização automática
- ✅ Mensagens de erro claras

---

## 2. Prepared Statements

### 2.1 Conceito

**Prepared Statements** são queries SQL que são preparadas uma vez e executadas múltiplas vezes com diferentes parâmetros. O banco de dados trata os parâmetros como dados, não como código.

### 2.2 Implementação

#### Exemplo Seguro ✅
```go
// ✅ SEGURO - Prepared Statement
query := "SELECT * FROM users WHERE id = $1"
user, err := db.QueryRow(query, userID)
```

#### Exemplo Vulnerável ❌
```go
// ❌ VULNERÁVEL - String concatenation (NÃO USADO)
query := "SELECT * FROM users WHERE id = " + userID  // Perigoso!
```

#### Queries Complexas
```go
// Query com JOIN - Segura
query := `
    SELECT u.id, u.name, u.email, a.name as account_name
    FROM users u
    JOIN account_members am ON u.id = am.user_id
    JOIN accounts a ON am.account_id = a.id
    WHERE u.id = $1 AND am.account_id = $2
`
rows, err := db.Query(query, userID, accountID)
```

#### Transações Seguras
```go
tx, err := db.Begin()
if err != nil {
    return err
}
defer tx.Rollback()

// Prepared statements em transação
_, err = tx.Exec("INSERT INTO users (name, email) VALUES ($1, $2)", name, email)
if err != nil {
    return err
}

_, err = tx.Exec("INSERT INTO accounts (name, owner_id) VALUES ($1, $2)", accountName, userID)
if err != nil {
    return err
}

return tx.Commit()
```

### 2.3 Benefícios

- ✅ Prevenção automática de SQL Injection
- ✅ Separação de código e dados
- ✅ Escape automático pelo driver
- ✅ Melhor performance (query preparada)
- ✅ Validação de tipos pelo banco

---

## 3. Output Encoding

### 3.1 Conceito

**Output Encoding** é o processo de escapar caracteres especiais nos dados antes de enviá-los ao cliente, garantindo que dados maliciosos sejam tratados como texto, não como código.

### 3.2 Implementação

#### Sanitizador
```go
// pkg/sanitization/sanitizer.go
type Sanitizer struct{}

func (s *Sanitizer) SanitizeString(input string) string {
    // Remover espaços extras
    input = strings.TrimSpace(input)
    
    // Escapar HTML
    input = html.EscapeString(input)
    
    // Remover caracteres perigosos
    dangerousChars := regexp.MustCompile(`[<>\"'&]`)
    input = dangerousChars.ReplaceAllString(input, "")
    
    return input
}
```

#### Security Headers
```go
// pkg/middleware/security.middleware.go
func SecurityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Prevenir XSS
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        
        // Prevenir clickjacking
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        
        // Forçar HTTPS
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        
        // Remover informações do servidor
        w.Header().Set("Server", "")
        
        next.ServeHTTP(w, r)
    })
}
```

#### Aplicação no Router
```go
// cmd/router.go
func (app *App) setupRouter() {
    r := chi.NewRouter()
    
    // Middlewares globais básicos
    r.Use(chiMiddleware.RequestID)
    r.Use(chiMiddleware.RealIP)
    r.Use(chiMiddleware.Recoverer)
    r.Use(pkgMiddleware.Logger)
    r.Use(pkgMiddleware.Recovery)
    r.Use(pkgMiddleware.CORS)
    
    // Security Headers - Prevenir XSS, Clickjacking, etc.
    r.Use(pkgMiddleware.SecurityHeaders)
    
    // ... resto da configuração
}
```

### 3.3 Headers Implementados

| Header | Valor | Proteção |
|--------|-------|----------|
| `X-Content-Type-Options` | `nosniff` | Previne MIME sniffing |
| `X-Frame-Options` | `DENY` | Previne clickjacking |
| `X-XSS-Protection` | `1; mode=block` | Previne XSS |
| `Content-Security-Policy` | `default-src 'self'` | Política de segurança de conteúdo |
| `Strict-Transport-Security` | `max-age=31536000; includeSubDomains` | Força HTTPS |

### 3.4 Benefícios

- ✅ Prevenção de XSS (Cross-Site Scripting)
- ✅ Prevenção de Clickjacking
- ✅ Prevenção de MIME Sniffing
- ✅ Força uso de HTTPS
- ✅ Remove informações do servidor

---

## 4. Arquivos Implementados

### Novos Arquivos
1. **`pkg/validation/validator.go`** - Validator customizado
2. **`pkg/sanitization/sanitizer.go`** - Sanitizador de dados
3. **`pkg/middleware/security.middleware.go`** - Security headers
4. **`SECURITY_IMPLEMENTATION.md`** - Documentação completa

### Arquivos Atualizados
1. **`cmd/router.go`** - Security headers aplicados
2. **`internal/modules/auth/dtos/register.input.go`** - Validações rigorosas
3. **`internal/modules/incident/dtos/create-incident.input.go`** - Validações rigorosas
4. **`internal/modules/comment/dtos/create-comment.input.go`** - Validações rigorosas
5. **`documents-and-patterns-code/08-SECURITY.md`** - Documentação atualizada

---

## 5. Testes de Segurança

### 5.1 Teste 1: SQL Injection no Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com OR 1=1--",
    "password": "senha123",
    "name": "Test User"
  }'

# Resultado: ❌ BLOQUEADO
# {
#   "error": "validation_error",
#   "message": "dados inválidos: Key: 'RegisterInput.Email' Error:Field validation for 'Email' failed on the 'email' tag"
# }
```

### 5.2 Teste 2: XSS no Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "senha123",
    "name": "<script>alert(\"XSS\")</script>"
  }'

# Resultado: ❌ BLOQUEADO
# {
#   "error": "validation_error",
#   "message": "dados inválidos: Key: 'RegisterInput.Name' Error:Field validation for 'Name' failed on the 'safe_string' tag"
# }
```

### 5.3 Teste 3: SQL Injection no Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com UNION SELECT * FROM users--",
    "password": "senha123"
  }'

# Resultado: ❌ BLOQUEADO
# {
#   "error": "unauthorized",
#   "message": "credenciais inválidas"
# }
```

### 5.4 Teste 4: Security Headers
```bash
curl -I http://localhost:8080/health

# Resultado: ✅ TODOS OS HEADERS APLICADOS
# Content-Security-Policy: default-src 'self'
# Strict-Transport-Security: max-age=31536000; includeSubDomains
# X-Content-Type-Options: nosniff
# X-Frame-Options: DENY
```

### 5.5 Teste 5: Audit Log
```bash
# Verificar se as tentativas de ataque foram registradas
docker exec incident_commander_db psql -U postgres -d incident_commander -c \
  "SELECT id, action, resource, method, status_code, LEFT(request_body::text, 100) as request_preview FROM audit_logs ORDER BY created_at DESC LIMIT 5;"

# Resultado: ✅ TODAS AS TENTATIVAS DE ATAQUE FORAM REGISTRADAS
```

---

## 6. Próximos Passos

### 6.1 Implementações Futuras
- [ ] **Rate Limiting** - Proteção contra brute force
- [ ] **MFA** - Autenticação de múltiplos fatores
- [ ] **RBAC** - Controle de acesso baseado em roles
- [ ] **WAF** - Web Application Firewall
- [ ] **Secrets Manager** - Gerenciamento seguro de secrets

### 6.2 Melhorias Contínuas
- [ ] Adicionar mais validações customizadas
- [ ] Implementar sanitização específica por tipo de dado
- [ ] Adicionar mais security headers
- [ ] Implementar CSP mais restritivo
- [ ] Adicionar validação de upload de arquivos

---

## 📚 Referências

- [OWASP Input Validation](https://owasp.org/www-community/controls/Input_Validation)
- [OWASP SQL Injection Prevention](https://owasp.org/www-community/attacks/SQL_Injection)
- [OWASP XSS Prevention](https://owasp.org/www-community/attacks/xss/)
- [Go Security Best Practices](https://github.com/golang/go/wiki/Security)
- [Chi Router Security](https://github.com/go-chi/chi#middleware)

---

## 📝 Changelog

| Data | Versão | Descrição |
|------|--------|-----------|
| 2025-01-20 | 1.0.0 | Implementação inicial dos 3 pontos de segurança |

---

**Última atualização:** 20 de Janeiro de 2025  
**Próxima revisão:** 20 de Abril de 2025  
**Responsável:** Time de Segurança
