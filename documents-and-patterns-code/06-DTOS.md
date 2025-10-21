# DTOs de Entrada e Saída - – Incident Commander

## Descrição
Este documento descreve os padrões para DTOs (Data Transfer Objects) de entrada e saída no backend Go, garantindo validação de dados, transformações automáticas e separação clara entre DTOs de entrada e saída.

## Convenções Gerais

### Nomenclatura

- **Entrada (Request ou Função)**: Sufixo `Input`
  - Exemplo: `CreateAccountInput`, `UpdateAccountInput`, `LoginInput`

- **Saída (Response)**: Sufixo `Output`
  - Exemplo: `AccountOutput`, `UserOutput`, `IncidentOutput`

### Estrutura Geral

- Use `struct` para DTOs
- Tags para validação, binding e serialização
- Métodos de validação customizados quando necessário

### Tags Comuns

- `json`: Serialização JSON
- `validate`: Validação com validator
- `binding`: Binding do Gin
- `db`: Mapeamento com banco de dados (quando aplicável)

## DTOs de Entrada (Input DTOs)

### Regras

1. **Validar sempre os campos** com tags `validate`
2. **Usar `binding:"required"`** para campos obrigatórios no Gin
3. **Campos opcionais** devem ser ponteiros (`*string`, `*int`, etc)
4. **Transformações** devem ser feitas em métodos separados
5. **Documentar** cada campo com comentários

### Exemplo Simples

```go
package account

import (
    "strings"
    
    "github.com/go-playground/validator/v10"
)

// CreateAccountInput representa os dados de entrada para criação de conta
type CreateAccountInput struct {
    Email    string `json:"email" binding:"required,email" validate:"required,email"`
    Password string `json:"password" binding:"required,min=8" validate:"required,min=8"`
    Name     string `json:"name" binding:"required" validate:"required,max=100"`
}

// Validate valida os dados de entrada
func (i *CreateAccountInput) Validate() error {
    v := validator.New()
    return v.Struct(i)
}

// Sanitize sanitiza os dados de entrada
func (i *CreateAccountInput) Sanitize() {
    // Transforma email para lowercase
    i.Email = strings.ToLower(strings.TrimSpace(i.Email))
    
    // Remove espaços extras do nome
    i.Name = strings.TrimSpace(i.Name)
}
```

### Exemplo com Campos Opcionais

```go
// UpdateAccountInput representa os dados de entrada para atualização de conta
type UpdateAccountInput struct {
    Name     *string `json:"name,omitempty" validate:"omitempty,max=100"`
    Email    *string `json:"email,omitempty" validate:"omitempty,email"`
    Password *string `json:"password,omitempty" validate:"omitempty,min=8"`
}

// Validate valida os dados de entrada
func (i *UpdateAccountInput) Validate() error {
    v := validator.New()
    return v.Struct(i)
}

// Sanitize sanitiza os dados de entrada
func (i *UpdateAccountInput) Sanitize() {
    if i.Name != nil {
        name := strings.TrimSpace(*i.Name)
        i.Name = &name
    }
    
    if i.Email != nil {
        email := strings.ToLower(strings.TrimSpace(*i.Email))
        i.Email = &email
    }
}
```

### Exemplo com Enum

```go
// IncidentStatus representa o status de um incidente
type IncidentStatus string

const (
    IncidentStatusOpen       IncidentStatus = "open"
    IncidentStatusInProgress IncidentStatus = "in_progress"
    IncidentStatusResolved   IncidentStatus = "resolved"
    IncidentStatusClosed     IncidentStatus = "closed"
)

// CreateIncidentInput representa os dados de entrada para criação de incidente
type CreateIncidentInput struct {
    Title       string         `json:"title" binding:"required" validate:"required,max=255"`
    Description string         `json:"description" binding:"required" validate:"required"`
    Status      IncidentStatus `json:"status" binding:"required" validate:"required,oneof=open in_progress resolved closed"`
    UserID      int64          `json:"user_id" binding:"required" validate:"required"`
}

// Validate valida os dados de entrada
func (i *CreateIncidentInput) Validate() error {
    v := validator.New()
    
    // Validação customizada do enum
    if !i.Status.IsValid() {
        return errors.NewValidationError("status inválido")
    }
    
    return v.Struct(i)
}

// IsValid verifica se o status é válido
func (s IncidentStatus) IsValid() bool {
    switch s {
    case IncidentStatusOpen, IncidentStatusInProgress, IncidentStatusResolved, IncidentStatusClosed:
        return true
    default:
        return false
    }
}
```

### Exemplo com Validação Customizada

```go
// PhoneNumber valida um número de telefone
func PhoneNumber(fl validator.FieldLevel) bool {
    phone := fl.Field().String()
    
    // Remove caracteres não numéricos
    phone = strings.ReplaceAll(phone, " ", "")
    phone = strings.ReplaceAll(phone, "-", "")
    phone = strings.ReplaceAll(phone, "(", "")
    phone = strings.ReplaceAll(phone, ")", "")
    
    // Verifica se tem 10 ou 11 dígitos
    if len(phone) < 10 || len(phone) > 11 {
        return false
    }
    
    // Verifica se são apenas números
    for _, char := range phone {
        if char < '0' || char > '9' {
            return false
        }
    }
    
    return true
}

// CreateUserInput representa os dados de entrada para criação de usuário
type CreateUserInput struct {
    Name  string `json:"name" binding:"required" validate:"required,max=100"`
    Email string `json:"email" binding:"required,email" validate:"required,email"`
    Phone string `json:"phone" binding:"required" validate:"required,phone_number"`
}

// Validate valida os dados de entrada
func (i *CreateUserInput) Validate() error {
    v := validator.New()
    
    // Registra validação customizada
    v.RegisterValidation("phone_number", PhoneNumber)
    
    return v.Struct(i)
}
```

## DTOs de Saída (Output DTOs)

### Regras

1. **Sempre expor os campos** com tags `json`
2. **Ocultar campos sensíveis** usando `json:"-"`
3. **Usar `omitempty`** para campos opcionais
4. **Transformações simples** podem ser feitas diretamente na struct
5. **Não incluir** campos técnicos desnecessários (IDs internos, timestamps técnicos)

### Exemplo Simples

```go
// AccountOutput representa os dados de saída da API
type AccountOutput struct {
    ID        int64     `json:"id"`
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    IsActive  bool      `json:"is_active"`
    CreatedAt time.Time `json:"created_at"`
}

// ToOutput converte Account para AccountOutput
func (a *Account) ToOutput() *AccountOutput {
    return &AccountOutput{
        ID:        a.ID,
        Email:     a.Email,
        Name:      a.Name,
        IsActive:  a.IsActive,
        CreatedAt: a.CreatedAt,
    }
}
```

### Exemplo com Campos Ocultos

```go
// Account representa a entidade account
type Account struct {
    ID           int64     `db:"id"`
    Email        string    `db:"email"`
    Name         string    `db:"name"`
    PasswordHash string    `db:"password_hash"` // Campo sensível
    IsActive     bool      `db:"is_active"`
    CreatedAt    time.Time `db:"created_at"`
}

// AccountOutput representa os dados de saída da API
type AccountOutput struct {
    ID        int64     `json:"id"`
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    IsActive  bool      `json:"is_active"`
    CreatedAt time.Time `json:"created_at"`
}

// ToOutput converte Account para AccountOutput
func (a *Account) ToOutput() *AccountOutput {
    return &AccountOutput{
        ID:        a.ID,
        Email:     a.Email,
        Name:      a.Name,
        IsActive:  a.IsActive,
        CreatedAt: a.CreatedAt,
    }
}
```

### Exemplo com Transformações

```go
// AccountOutput representa os dados de saída da API
type AccountOutput struct {
    ID        int64     `json:"id"`
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    IsActive  bool      `json:"is_active"`
    CreatedAt time.Time `json:"created_at"`
}

// ToOutput converte Account para AccountOutput
func (a *Account) ToOutput() *AccountOutput {
    return &AccountOutput{
        ID:        a.ID,
        Email:     a.Email,
        Name:      a.Name,
        IsActive:  a.IsActive,
        CreatedAt: a.CreatedAt,
    }
}

// ToOutputList converte uma lista de Account para AccountOutput
func ToOutputList(accounts []*Account) []*AccountOutput {
    outputs := make([]*AccountOutput, len(accounts))
    for i, account := range accounts {
        outputs[i] = account.ToOutput()
    }
    return outputs
}
```

### Exemplo com Objetos Aninhados

```go
// IncidentOutput representa os dados de saída da API
type IncidentOutput struct {
    ID          int64          `json:"id"`
    Title       string         `json:"title"`
    Description string         `json:"description"`
    Status      IncidentStatus `json:"status"`
    User        *UserOutput    `json:"user,omitempty"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   *time.Time     `json:"updated_at,omitempty"`
}

// UserOutput representa os dados de saída do usuário
type UserOutput struct {
    ID    int64  `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

// ToOutput converte Incident para IncidentOutput
func (i *Incident) ToOutput() *IncidentOutput {
    output := &IncidentOutput{
        ID:          i.ID,
        Title:       i.Title,
        Description: i.Description,
        Status:      i.Status,
        CreatedAt:   i.CreatedAt,
        UpdatedAt:   i.UpdatedAt,
    }
    
    // Inclui dados do usuário se disponível
    if i.User != nil {
        output.User = &UserOutput{
            ID:    i.User.ID,
            Name:  i.User.Name,
            Email: i.User.Email,
        }
    }
    
    return output
}
```

## Uso nos Handlers

### DTO de Entrada

```go
// CreateAccount cria uma nova conta
func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var input CreateAccountInput
    
    // Bind e validação
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "validation_error",
            "message": "Dados inválidos",
        })
        return
    }
    
    // Sanitização
    input.Sanitize()
    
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
        c.Error(err)
        return
    }
    
    c.JSON(http.StatusCreated, output)
}
```

### DTO de Saída

```go
// GetAccount obtém uma conta por ID
func (h *AccountHandler) GetAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        c.Error(errors.NewValidationError("ID inválido"))
        return
    }
    
    ctx := c.Request.Context()
    account, err := h.service.GetByID(ctx, id)
    if err != nil {
        c.Error(err)
        return
    }
    
    c.JSON(http.StatusOK, account)
}
```

## Uso nos Services

### DTO de Entrada

```go
// CreateAccount cria uma nova conta
func (s *accountService) CreateAccount(ctx context.Context, input CreateAccountInput) (*AccountOutput, error) {
    // Validação de negócio
    existing, err := s.repo.FindByEmail(ctx, input.Email)
    if err != nil {
        return nil, err
    }
    
    if existing != nil {
        return nil, errors.NewDuplicatedEntityError("email já cadastrado")
    }
    
    // Hash da senha
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, errors.NewInternalError("erro ao gerar hash da senha")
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
    return created.ToOutput(), nil
}
```

### DTO de Saída

```go
// GetByID obtém uma conta por ID
func (s *accountService) GetByID(ctx context.Context, id int64) (*AccountOutput, error) {
    account, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    if account == nil {
        return nil, errors.NewNotFoundError("conta não encontrada")
    }
    
    return account.ToOutput(), nil
}
```

## Boas Práticas

### 1. Separação Clara
- DTOs de entrada e saída devem ser separados
- Não reutilize DTOs de entrada como saída

### 2. Validação
- Valide sempre os dados de entrada
- Use validações customizadas quando necessário

### 3. Transformações
- Faça transformações simples em métodos dedicados
- Mantenha a lógica de negócio nos services

### 4. Campos Sensíveis
- Nunca exponha senhas, tokens ou dados sensíveis
- Use `json:"-"` para ocultar campos

### 5. Documentação
- Documente cada campo com comentários
- Use exemplos quando necessário

### 6. Testabilidade
- DTOs devem ser fáceis de testar
- Crie testes para validações customizadas

## Exemplo de Teste

```go
package account_test

import (
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/your-project/internal/modules/account"
)

func TestCreateAccountInput_Validate(t *testing.T) {
    tests := []struct {
        name    string
        input   account.CreateAccountInput
        wantErr bool
    }{
        {
            name: "valid input",
            input: account.CreateAccountInput{
                Email:    "test@example.com",
                Password: "password123",
                Name:     "Test User",
            },
            wantErr: false,
        },
        {
            name: "invalid email",
            input: account.CreateAccountInput{
                Email:    "invalid-email",
                Password: "password123",
                Name:     "Test User",
            },
            wantErr: true,
        },
        {
            name: "short password",
            input: account.CreateAccountInput{
                Email:    "test@example.com",
                Password: "short",
                Name:     "Test User",
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.input.Validate()
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

## Observações

1. **Validação**: Use `go-playground/validator` para validações
2. **Binding**: Use tags `binding` do Gin para validação automática
3. **Transformações**: Mantenha transformações simples nos DTOs
4. **Testes**: Teste validações e transformações
5. **Documentação**: Documente DTOs complexos

