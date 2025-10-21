# Tratamento de Erros - Incident Commander

## Descrição
Este documento descreve o padrão de tratamento de erros adotado no projeto, garantindo clareza nos logs, padronização das respostas das APIs e diminuindo a complexidade da manutenção do código.

## Princípios

1. **Evitar try/catch sempre que possível**: Em Go, não temos try/catch, mas devemos evitar panic desnecessário
2. **Logs ricos e detalhados**: Cada erro gera logs contendo arquivo, linha, classe de erro e mensagem descritiva
3. **Erros personalizados**: Sempre que possível, criamos tipos de erro específicos
4. **Toda classe de erro precisa herdar de BaseError**: Define código HTTP e mensagem

## Estrutura dos Erros Personalizados

### BaseError

Todas as classes personalizadas devem implementar a interface `Error` e incluir métodos para obter o código HTTP e a mensagem:

```go
package errors

import (
    "fmt"
    "strings"
)

// Error define a interface para erros personalizados
type Error interface {
    error
    HTTPCode() int
    Message() string
}

// BaseError é a estrutura base para todos os erros personalizados
type BaseError struct {
    httpCode int
    message  string
}

// NewBaseError cria uma nova instância de BaseError
func NewBaseError(httpCode int, message string) *BaseError {
    return &BaseError{
        httpCode: httpCode,
        message:  message,
    }
}

// Error implementa a interface error
func (e *BaseError) Error() string {
    return e.message
}

// HTTPCode retorna o código HTTP associado ao erro
func (e *BaseError) HTTPCode() int {
    return e.httpCode
}

// Message retorna a mensagem do erro
func (e *BaseError) Message() string {
    return e.message
}

// sanitizeMessage remove quebras de linha e espaços desnecessários
func sanitizeMessage(message string) string {
    // Remove quebras de linha
    message = strings.ReplaceAll(message, "\n", " ")
    // Remove espaços múltiplos
    for strings.Contains(message, "  ") {
        message = strings.ReplaceAll(message, "  ", " ")
    }
    return strings.TrimSpace(message)
}
```

## Classes de Erro Padrão

### 1. NotFoundError

Usado quando uma entidade não é encontrada.

```go
package errors

import "net/http"

// NotFoundError representa um erro de entidade não encontrada
type NotFoundError struct {
    *BaseError
}

// NewNotFoundError cria uma nova instância de NotFoundError
func NewNotFoundError(message string) *NotFoundError {
    return &NotFoundError{
        BaseError: NewBaseError(http.StatusNotFound, sanitizeMessage(message)),
    }
}
```

### 2. ValidationError

Usado quando há erro de validação de dados.

```go
package errors

import "net/http"

// ValidationError representa um erro de validação
type ValidationError struct {
    *BaseError
}

// NewValidationError cria uma nova instância de ValidationError
func NewValidationError(message string) *ValidationError {
    return &ValidationError{
        BaseError: NewBaseError(http.StatusBadRequest, sanitizeMessage(message)),
    }
}
```

### 3. UnauthorizedError

Usado quando há erro de autenticação.

```go
package errors

import "net/http"

// UnauthorizedError representa um erro de autenticação
type UnauthorizedError struct {
    *BaseError
}

// NewUnauthorizedError cria uma nova instância de UnauthorizedError
func NewUnauthorizedError(message string) *UnauthorizedError {
    return &UnauthorizedError{
        BaseError: NewBaseError(http.StatusUnauthorized, sanitizeMessage(message)),
    }
}
```

### 4. ForbiddenError

Usado quando há erro de autorização (sem permissão).

```go
package errors

import "net/http"

// ForbiddenError representa um erro de autorização
type ForbiddenError struct {
    *BaseError
}

// NewForbiddenError cria uma nova instância de ForbiddenError
func NewForbiddenError(message string) *ForbiddenError {
    return &ForbiddenError{
        BaseError: NewBaseError(http.StatusForbidden, sanitizeMessage(message)),
    }
}
```

### 5. DuplicatedEntityError

Usado quando há conflito em dados únicos (ex: email já cadastrado).

```go
package errors

import "net/http"

// DuplicatedEntityError representa um erro de entidade duplicada
type DuplicatedEntityError struct {
    *BaseError
}

// NewDuplicatedEntityError cria uma nova instância de DuplicatedEntityError
func NewDuplicatedEntityError(message string) *DuplicatedEntityError {
    return &DuplicatedEntityError{
        BaseError: NewBaseError(http.StatusConflict, sanitizeMessage(message)),
    }
}
```

### 6. InternalProviderError

Usado quando há erros internos relacionados a provedores externos (banco de dados, AWS, etc).

```go
package errors

import "net/http"

// InternalProviderError representa um erro de provedor externo
type InternalProviderError struct {
    *BaseError
}

// NewInternalProviderError cria uma nova instância de InternalProviderError
func NewInternalProviderError(message string) *InternalProviderError {
    return &InternalProviderError{
        BaseError: NewBaseError(http.StatusInternalServerError, sanitizeMessage(message)),
    }
}
```

### 7. InternalError

Usado para erros internos genéricos.

```go
package errors

import "net/http"

// InternalError representa um erro interno genérico
type InternalError struct {
    *BaseError
}

// NewInternalError cria uma nova instância de InternalError
func NewInternalError(message string) *InternalError {
    return &InternalError{
        BaseError: NewBaseError(http.StatusInternalServerError, sanitizeMessage(message)),
    }
}
```

## Padrão de Resposta em Caso de Erro

Todas as APIs seguem o mesmo formato de resposta:

```json
{
  "error": "error_code",
  "message": "Mensagem de erro"
}
```

### Campos da Resposta

- **error**: Código do erro (ex: `not_found`, `validation_error`, `unauthorized`)
- **message**: Mensagem descritiva do erro

### Exemplo de Resposta

```json
{
  "error": "not_found",
  "message": "Conta não encontrada"
}
```

## Middleware de Tratamento de Erros

```go
package middleware

import (
    "net/http"
    
    "github.com/gin-gonic/gin"
    "github.com/your-project/pkg/errors"
)

// ErrorHandlerMiddleware trata erros de forma centralizada
func ErrorHandlerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        // Verifica se há erros
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err
            
            // Verifica se é um erro personalizado
            if customErr, ok := err.(errors.Error); ok {
                c.JSON(customErr.HTTPCode(), gin.H{
                    "error":   getErrorCode(customErr),
                    "message": customErr.Message(),
                })
                return
            }
            
            // Erro genérico
            c.JSON(http.StatusInternalServerError, gin.H{
                "error":   "internal_error",
                "message": "Erro interno do servidor",
            })
        }
    }
}

// getErrorCode converte o tipo de erro para código string
func getErrorCode(err errors.Error) string {
    switch err.(type) {
    case *errors.NotFoundError:
        return "not_found"
    case *errors.ValidationError:
        return "validation_error"
    case *errors.UnauthorizedError:
        return "unauthorized"
    case *errors.ForbiddenError:
        return "forbidden"
    case *errors.DuplicatedEntityError:
        return "duplicated_entity"
    case *errors.InternalProviderError:
        return "internal_provider_error"
    default:
        return "internal_error"
    }
}
```

## Uso nos Handlers

```go
package account

import (
    "net/http"
    
    "github.com/gin-gonic/gin"
    "github.com/your-project/pkg/errors"
)

// GetAccount obtém uma conta por ID
func (h *AccountHandler) GetAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        // Retorna erro de validação
        c.Error(errors.NewValidationError("ID inválido"))
        return
    }
    
    account, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        // Propaga o erro (será tratado pelo middleware)
        c.Error(err)
        return
    }
    
    c.JSON(http.StatusOK, account)
}
```

## Uso nos Services

```go
package account

import (
    "context"
    "errors"
    
    "github.com/your-project/pkg/errors"
)

// GetByID obtém uma conta por ID
func (s *accountService) GetByID(ctx context.Context, id int64) (*AccountOutput, error) {
    account, err := s.repo.FindByID(ctx, id)
    if err != nil {
        // Log do erro original
        log.Error("erro ao buscar conta", "id", id, "error", err)
        
        // Retorna erro personalizado
        return nil, errors.NewInternalProviderError("erro ao buscar conta")
    }
    
    if account == nil {
        return nil, errors.NewNotFoundError("conta não encontrada")
    }
    
    return &AccountOutput{
        ID:        account.ID,
        Email:     account.Email,
        Name:      account.Name,
        CreatedAt: account.CreatedAt,
    }, nil
}

// CreateAccount cria uma nova conta
func (s *accountService) CreateAccount(ctx context.Context, input CreateAccountInput) (*AccountOutput, error) {
    // Validação de negócio
    existing, err := s.repo.FindByEmail(ctx, input.Email)
    if err != nil {
        log.Error("erro ao verificar email", "email", input.Email, "error", err)
        return nil, errors.NewInternalProviderError("erro ao verificar email")
    }
    
    if existing != nil {
        return nil, errors.NewDuplicatedEntityError("email já cadastrado")
    }
    
    // Cria a conta
    account, err := s.repo.Create(ctx, &Account{
        Email:    input.Email,
        Name:     input.Name,
        Password: input.Password,
    })
    if err != nil {
        log.Error("erro ao criar conta", "email", input.Email, "error", err)
        return nil, errors.NewInternalProviderError("erro ao criar conta")
    }
    
    return &AccountOutput{
        ID:        account.ID,
        Email:     account.Email,
        Name:      account.Name,
        CreatedAt: account.CreatedAt,
    }, nil
}
```

## Logs Estruturados

```go
package logger

import (
    "os"
    
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

// Init inicializa o logger
func Init() {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
    log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

// LogError registra um erro com contexto
func LogError(message string, fields map[string]interface{}) {
    log.Error().Fields(fields).Msg(message)
}

// LogInfo registra uma informação com contexto
func LogInfo(message string, fields map[string]interface{}) {
    log.Info().Fields(fields).Msg(message)
}
```

## Exemplo Completo

```go
package account

import (
    "context"
    "net/http"
    
    "github.com/gin-gonic/gin"
    "github.com/your-project/pkg/errors"
    "github.com/your-project/pkg/logger"
)

// CreateAccount cria uma nova conta
func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var input CreateAccountInput
    
    // Bind e validação
    if err := c.ShouldBindJSON(&input); err != nil {
        logger.LogError("erro ao fazer bind do JSON", map[string]interface{}{
            "error": err.Error(),
        })
        c.Error(errors.NewValidationError("dados inválidos"))
        return
    }
    
    // Chama o service
    ctx := c.Request.Context()
    output, err := h.service.CreateAccount(ctx, input)
    if err != nil {
        // O erro será tratado pelo middleware
        c.Error(err)
        return
    }
    
    logger.LogInfo("conta criada com sucesso", map[string]interface{}{
        "account_id": output.ID,
        "email":      output.Email,
    })
    
    c.JSON(http.StatusCreated, output)
}
```

## Boas Práticas

### 1. Sempre Use Erros Tipados
```go
// ❌ Errado
return nil, fmt.Errorf("conta não encontrada")

// ✅ Correto
return nil, errors.NewNotFoundError("conta não encontrada")
```

### 2. Log do Erro Original
```go
// Sempre registre o erro original nos logs
if err != nil {
    log.Error("erro ao buscar conta", "id", id, "error", err)
    return nil, errors.NewInternalProviderError("erro ao buscar conta")
}
```

### 3. Não Exponha Detalhes Internos
```go
// ❌ Errado
return nil, errors.NewInternalError(err.Error())

// ✅ Correto
log.Error("erro ao criar conta", "error", err)
return nil, errors.NewInternalError("erro ao criar conta")
```

### 4. Use Erros Específicos
```go
// ❌ Errado
return nil, errors.NewValidationError("erro")

// ✅ Correto
return nil, errors.NewDuplicatedEntityError("email já cadastrado")
```

### 5. Contexto nos Logs
```go
// Sempre inclua contexto relevante nos logs
log.Error("erro ao criar conta", map[string]interface{}{
    "email": input.Email,
    "error": err.Error(),
})
```

## Observações

1. **Erros Internos (500)**: Nunca exponha o motivo real do erro como resposta da requisição. O detalhe do erro deve aparecer apenas nos logs
2. **Logs Estruturados**: Use zerolog ou similar para logs estruturados
3. **Rastreamento**: Use `x-request-id` para rastrear requisições
4. **Testes**: Teste o tratamento de erros em testes unitários e de integração

