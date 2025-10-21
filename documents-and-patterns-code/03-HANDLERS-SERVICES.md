# Handlers e Services - – Incident Commander

## Descrição
Este documento descreve os padrões de código e arquitetura para Handlers e Services em Go. A arquitetura segue uma separação clara de responsabilidades entre Handlers e Services, garantindo organização, testabilidade e manutenção simples do código.

## Fluxo de uma Requisição

```
Request → Handler → Service → Repository → Database
                    ↓
Response ← Handler ← Service ← Repository ← Database
```

## Handlers (Controllers)

Os Handlers têm a responsabilidade de definir as rotas, métodos HTTP, validar entradas e controlar o fluxo da requisição até os serviços.

### Responsabilidades dos Handlers

1. **Definir rotas e métodos HTTP** (GET, POST, PATCH, DELETE, etc)
2. **Validar dados de entrada** usando DTOs e validators
3. **Definir o código HTTP de resposta** adequado
4. **Definir o tipo de autenticação** exigido nos endpoints
5. **Encaminhar a execução** para o Service responsável
6. **Formatar a resposta** usando DTOs de saída

### O que NÃO deve estar no Handler

Handlers não podem:
- Fazer queries diretamente no banco de dados
- Implementar regras de negócio
- Validar dados manualmente (além da validação de entrada)
- Manipular arquivos diretamente

Essas tarefas devem ser executadas pelos Services.

### Estrutura de um Handler

```go
package account

import (
    "context"
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

// AccountHandler define os handlers HTTP para account
type AccountHandler struct {
    service AccountService
}

// NewAccountHandler cria uma nova instância do handler
func NewAccountHandler(service AccountService) *AccountHandler {
    return &AccountHandler{
        service: service,
    }
}

// RegisterRoutes registra as rotas do handler
func (h *AccountHandler) RegisterRoutes(r *gin.RouterGroup) {
    accounts := r.Group("/accounts")
    {
        accounts.POST("", h.CreateAccount)
        accounts.GET("/:id", h.GetAccount)
        accounts.PUT("/:id", h.UpdateAccount)
        accounts.DELETE("/:id", h.DeleteAccount)
    }
}

// CreateAccount cria uma nova conta
// @Summary      Cria uma nova conta
// @Description  Cria uma nova conta de usuário
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        body body CreateAccountInput true "Dados da conta"
// @Success      201  {object}  AccountOutput
// @Failure      400  {object}  ErrorResponse
// @Failure      409  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /accounts [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var input CreateAccountInput
    
    // Bind e validação
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid_request",
            "message": "Dados inválidos",
        })
        return
    }
    
    // Validação customizada
    if err := input.Validate(); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "validation_error",
            "message": err.Error(),
        })
        return
    }
    
    // Chama o service
    ctx := c.Request.Context()
    output, err := h.service.CreateAccount(ctx, input)
    if err != nil {
        handleError(c, err)
        return
    }
    
    c.JSON(http.StatusCreated, output)
}

// GetAccount obtém uma conta por ID
func (h *AccountHandler) GetAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid_id",
            "message": "ID inválido",
        })
        return
    }
    
    ctx := c.Request.Context()
    account, err := h.service.GetByID(ctx, id)
    if err != nil {
        handleError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, account)
}

// handleError trata erros de forma padronizada
func handleError(c *gin.Context, err error) {
    switch e := err.(type) {
    case *errors.NotFoundError:
        c.JSON(http.StatusNotFound, gin.H{
            "error": "not_found",
            "message": e.Message,
        })
    case *errors.ValidationError:
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "validation_error",
            "message": e.Message,
        })
    case *errors.DuplicatedEntityError:
        c.JSON(http.StatusConflict, gin.H{
            "error": "duplicated_entity",
            "message": e.Message,
        })
    case *errors.UnauthorizedError:
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "unauthorized",
            "message": e.Message,
        })
    default:
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "internal_error",
            "message": "Erro interno do servidor",
        })
    }
}
```

## Services

Os Services concentram a lógica de negócio e as integrações externas da aplicação. Cada Service deve ser responsável por um contexto único — normalmente relacionado a uma entidade ou módulo.

### Responsabilidades dos Services

1. **Executar regras de negócio** e validações complexas
2. **Realizar operações** de leitura e escrita no banco de dados (via Repository)
3. **Integrar com provedores externos** (ex: AWS, APIs, mensageria)
4. **Validar dados** usando helpers e validators
5. **Interagir com outros services** quando necessário

### O que NÃO deve estar em um Service

Services não podem:
- Definir rotas ou autenticação (responsabilidade do handler)
- Retornar DTOs de saída diretamente (responsabilidade do handler)
- Fazer queries SQL diretamente (responsabilidade do repository)

### Estrutura de um Service

```go
package account

import (
    "context"
    "errors"
    
    "golang.org/x/crypto/bcrypt"
)

// AccountService define os métodos de negócio para account
type AccountService interface {
    CreateAccount(ctx context.Context, input CreateAccountInput) (*AccountOutput, error)
    GetByID(ctx context.Context, id int64) (*AccountOutput, error)
    GetByEmail(ctx context.Context, email string) (*Account, error)
    UpdateAccount(ctx context.Context, id int64, input UpdateAccountInput) (*AccountOutput, error)
    DeleteAccount(ctx context.Context, id int64) error
}

// accountService implementa AccountService
type accountService struct {
    repo AccountRepository
}

// NewAccountService cria uma nova instância do serviço
func NewAccountService(repo AccountRepository) AccountService {
    return &accountService{
        repo: repo,
    }
}

// CreateAccount cria uma nova conta
func (s *accountService) CreateAccount(ctx context.Context, input CreateAccountInput) (*AccountOutput, error) {
    // Validação de negócio
    if err := s.validateEmail(ctx, input.Email); err != nil {
        return nil, err
    }
    
    // Hash da senha
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, errors.New("erro ao gerar hash da senha")
    }
    
    // Cria a entidade
    account := &Account{
        Email:        input.Email,
        Name:         input.Name,
        PasswordHash: string(hashedPassword),
        IsActive:     true,
    }
    
    // Salva no banco
    created, err := s.repo.Create(ctx, account)
    if err != nil {
        return nil, err
    }
    
    // Retorna DTO de saída
    return &AccountOutput{
        ID:        created.ID,
        Email:     created.Email,
        Name:      created.Name,
        CreatedAt: created.CreatedAt,
    }, nil
}

// GetByID obtém uma conta por ID
func (s *accountService) GetByID(ctx context.Context, id int64) (*AccountOutput, error) {
    account, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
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

// GetByEmail obtém uma conta por email
func (s *accountService) GetByEmail(ctx context.Context, email string) (*Account, error) {
    return s.repo.FindByEmail(ctx, email)
}

// UpdateAccount atualiza uma conta
func (s *accountService) UpdateAccount(ctx context.Context, id int64, input UpdateAccountInput) (*AccountOutput, error) {
    // Busca a conta existente
    account, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    if account == nil {
        return nil, errors.NewNotFoundError("conta não encontrada")
    }
    
    // Atualiza os campos
    if input.Name != nil {
        account.Name = *input.Name
    }
    
    if input.Email != nil {
        if err := s.validateEmail(ctx, *input.Email); err != nil {
            return nil, err
        }
        account.Email = *input.Email
    }
    
    // Salva as alterações
    updated, err := s.repo.Update(ctx, account)
    if err != nil {
        return nil, err
    }
    
    return &AccountOutput{
        ID:        updated.ID,
        Email:     updated.Email,
        Name:      updated.Name,
        CreatedAt: updated.CreatedAt,
    }, nil
}

// DeleteAccount remove uma conta
func (s *accountService) DeleteAccount(ctx context.Context, id int64) error {
    account, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }
    
    if account == nil {
        return errors.NewNotFoundError("conta não encontrada")
    }
    
    return s.repo.Delete(ctx, id)
}

// validateEmail valida se o email já existe
func (s *accountService) validateEmail(ctx context.Context, email string) error {
    existing, err := s.repo.FindByEmail(ctx, email)
    if err != nil {
        return err
    }
    
    if existing != nil {
        return errors.NewDuplicatedEntityError("email já cadastrado")
    }
    
    return nil
}
```

## Boas Práticas

### 1. Separação de Responsabilidades
- **Handler**: Apenas HTTP, validação de entrada, formatação de saída
- **Service**: Lógica de negócio, validações complexas, orquestração
- **Repository**: Acesso a dados, queries SQL

### 2. Injeção de Dependências
- Use interfaces para Services e Repositories
- Facilita testes e mock

### 3. Context
- Sempre passe `context.Context` como primeiro parâmetro
- Permite controle de timeout e cancelamento

### 4. Tratamento de Erros
- Use tipos de erro específicos
- Não exponha erros internos para o cliente

### 5. Validações
- Validação de formato no Handler (DTOs)
- Validação de negócio no Service

### 6. Testabilidade
- Services devem ser fáceis de testar
- Use interfaces para todas as dependências

## Exemplo de Teste

```go
package account_test

import (
    "context"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// Mock do Repository
type mockAccountRepository struct {
    mock.Mock
}

func (m *mockAccountRepository) Create(ctx context.Context, account *Account) (*Account, error) {
    args := m.Called(ctx, account)
    return args.Get(0).(*Account), args.Error(1)
}

func (m *mockAccountRepository) FindByID(ctx context.Context, id int64) (*Account, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*Account), args.Error(1)
}

// Teste do Service
func TestAccountService_CreateAccount(t *testing.T) {
    // Setup
    mockRepo := new(mockAccountRepository)
    service := NewAccountService(mockRepo)
    
    input := CreateAccountInput{
        Email:    "test@example.com",
        Password: "password123",
        Name:     "Test User",
    }
    
    expectedAccount := &Account{
        ID:        1,
        Email:     input.Email,
        Name:      input.Name,
        IsActive:  true,
    }
    
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(expectedAccount, nil)
    
    // Execute
    result, err := service.CreateAccount(context.Background(), input)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, expectedAccount.ID, result.ID)
    assert.Equal(t, expectedAccount.Email, result.Email)
    mockRepo.AssertExpectations(t)
}
```

## Organização de Arquivos

```
internal/modules/account/
├── account.handler.go       # Handlers HTTP
├── account.service.go       # Lógica de negócio
├── account.repository.go    # Acesso a dados
├── account.interface.go     # Interfaces (opcional)
└── account_test.go          # Testes
```

## Observações

1. **Se o Service tiver mais de 100 linhas**, considere separar em arquivos específicos:
   - `account.service.go` (métodos principais)
   - `account.validation.go` (validações)
   - `account.helper.go` (helpers internos)

2. **Use interfaces** para Services e Repositories para facilitar testes

3. **Sempre retorne erros tipados** para melhor tratamento no Handler

4. **Context é obrigatório** em todas as operações assíncronas

