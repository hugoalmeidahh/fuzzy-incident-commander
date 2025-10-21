# Boas Práticas: SOLID & Clean Code - – Incident Commander

## Descrição
Este documento descreve os padrões e boas práticas aplicados no desenvolvimento do backend em Go, garantindo código limpo, coeso, reutilizável e de fácil manutenção.

## Padrões Gerais

### Variáveis

- **Utilize `const`** sempre que o valor não mudar
- **Utilize `var`** apenas quando necessário
- **Evite variáveis globais** quando possível

```go
// ❌ Errado
var maxUsers = 100
var eventName = "Click"

// ✅ Correto
const MAX_USERS = 100
const EVENT_NAME = "Click"
```

### Strings

- **Prefira template literals** ao invés de concatenação
- **Use `fmt.Sprintf`** para formatação complexa

```go
// ❌ Errado
text := "Hello " + name

// ✅ Correto
text := fmt.Sprintf("Hello %s", name)
```

### Optional Chaining & Nullish Coalescing

- **Use ponteiros** para valores opcionais
- **Use valores padrão** quando necessário

```go
// ❌ Errado
city := "Unknown"
if user != nil && user.Address != nil {
    city = user.Address.City
}

// ✅ Correto
city := "Unknown"
if user.Address != nil {
    city = user.Address.City
}
```

### Estruturas Condicionais

- **Sempre use bloco `{}`** em if
- **Use switch** para múltiplas condições

```go
// ❌ Errado
if value == true {
    return "valid"
}

// ✅ Correto
if value == true {
    return "valid"
}
```

### Datas

- **Utilize `time.Time`** para manipulação de datas
- **Use `time.Time`** com timezone apropriado

```go
// ❌ Errado
now := time.Now()
expiration := now.Add(60 * time.Minute)

// ✅ Correto
now := time.Now()
expiration := now.Add(1 * time.Hour)
```

### Nomenclaturas

- **Constantes globais**: `UPPER_SNAKE_CASE`
- **JSON (entrada e saída de APIs)**: `snake_case`
- **Query params**: `snake_case`
- **Variáveis e funções**: `camelCase`
- **Estruturas e tipos**: `PascalCase`
- **Interfaces**: `PascalCase`, geralmente terminam com "er"

## Estruturas de Decisão

### Evite Mapeamento de Funções

Evite criar estruturas de controle baseadas em mapeamento de funções (como mapas com métodos dinâmicos) para controlar fluxos de decisão complexos.

**Problemas desse formato:**
- Dificulta a leitura e compreensão do fluxo
- Torna o debugging mais confuso
- Facilita a criação de inconsistências
- Quebra a previsibilidade

### Exemplo Não Recomendado

```go
// ❌ Errado
type InternalService struct {
    // ...
}

func (s *InternalService) HandleFinancialEvent(data InternalFinancialEventInput) error {
    financialActions := map[string]func(InternalFinancialEventInput) error{
        "deposit":         s.handleDeposit,
        "purchase":        s.handlePurchase,
        "deposit_finished": s.handleDepositFinished,
        "new_blockchain_account": s.handleNewBlockchainAccount,
    }
    
    handler, ok := financialActions[data.Action]
    if !ok {
        return errors.NewNotImplementedError("financial event " + data.Action)
    }
    
    return handler(data)
}
```

### Exemplo Recomendado

```go
// ✅ Correto
type InternalService struct {
    // ...
}

func (s *InternalService) HandleFinancialEvent(data InternalFinancialEventInput) error {
    switch data.Action {
    case "deposit":
        return s.handleDepositEvent(data)
    case "deposit_finished":
        return s.handleDepositFinishedEvent(data)
    case "purchase":
        return s.handlePurchaseEvent(data)
    case "new_blockchain_account":
        return s.handleNewBlockchainAccountEvent(data)
    default:
        return errors.NewNotImplementedError("financial event " + data.Action)
    }
}

func (s *InternalService) handleDepositEvent(data InternalFinancialEventInput) error {
    // Implementação
}

func (s *InternalService) handleDepositFinishedEvent(data InternalFinancialEventInput) error {
    // Implementação
}

func (s *InternalService) handlePurchaseEvent(data InternalFinancialEventInput) error {
    // Implementação
}

func (s *InternalService) handleNewBlockchainAccountEvent(data InternalFinancialEventInput) error {
    // Implementação
}
```

**Vantagens desse formato:**
- O fluxo é explícito e previsível
- Facilita a leitura — é possível ver todas as possibilidades
- Aumenta a segurança de manutenção
- Segue o Single Responsibility Principle (SRP)
- É mais fácil de depurar

## Padrões Arquiteturais

### Arquitetura em Módulos

- Cada módulo representa um contexto de negócio
- Apenas o módulo dono da entidade pode manipulá-la diretamente

**Exemplo:**
- O módulo `account` manipula a tabela `accounts`
- O módulo `auth` precisa consultar contas? Então deve injetar `AccountService`, nunca acessar o repositório diretamente

### Injeção de Dependências

- **Sempre prefira injeção de dependências** ao invés de instanciar classes diretamente
- **Use interfaces** para desacoplar dependências

```go
// ❌ Errado
type AccountHandler struct {
    repo *AccountRepository
}

func NewAccountHandler() *AccountHandler {
    return &AccountHandler{
        repo: NewAccountRepository(),
    }
}

// ✅ Correto
type AccountHandler struct {
    service AccountService
}

func NewAccountHandler(service AccountService) *AccountHandler {
    return &AccountHandler{
        service: service,
    }
}
```

## Responsabilidade de Arquivos

Cada arquivo deve ter uma única responsabilidade, seguindo SRP (Single Responsibility Principle).

### Handler
- Define as rotas e o método HTTP
- Chama o service apropriado
- Converte a resposta em um DTO de saída

### DTO de Entrada
- Faz validação inicial (tipos, tamanho, formato)
- Executa transformações básicas (lowercase em e-mail, parse de números, etc)

### Service
- Implementa a regra de negócio
- Faz validações complexas
- Pode chamar outros services e provedores externos

### DTO de Saída
- Documenta o formato de saída
- Remove campos sensíveis (ex: senhas)
- Aplica transformações simples para retorno

### Middleware
- Responsável por segurança/autorização
- Exemplo: validar token JWT

### Error
- Define erros padronizados
- Cada erro representa uma exceção clara de negócio ou técnica

### Helper
- Funções utilitárias puras e reutilizáveis
- Reduz duplicação de lógica em múltiplos lugares

### Constants
- Valores constantes e imutáveis utilizados em várias partes do código

## Aplicação dos Princípios SOLID

### S - Single Responsibility

Cada classe, função e arquivo tem uma responsabilidade clara.

```go
// ❌ Errado: handler faz tudo
type AccountHandler struct {
    db *sqlx.DB
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var input CreateAccountInput
    c.ShouldBindJSON(&input)
    
    // Validação
    if input.Email == "" {
        c.JSON(400, gin.H{"error": "email required"})
        return
    }
    
    // Regra de negócio
    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    
    // Query SQL
    query := "INSERT INTO accounts (email, name, password_hash) VALUES ($1, $2, $3) RETURNING id"
    var id int64
    h.db.QueryRow(query, input.Email, input.Name, hashedPassword).Scan(&id)
    
    c.JSON(201, gin.H{"id": id})
}

// ✅ Correto: handler delega responsabilidades
type AccountHandler struct {
    service AccountService
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var input CreateAccountInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.Error(errors.NewValidationError("dados inválidos"))
        return
    }
    
    output, err := h.service.CreateAccount(c.Request.Context(), input)
    if err != nil {
        c.Error(err)
        return
    }
    
    c.JSON(201, output)
}
```

### O - Open/Closed

Novas funcionalidades devem ser adicionadas estendendo o código existente, e não modificando regras já consolidadas.

```go
// Interface aberta para extensão
type PaymentProcessor interface {
    ProcessPayment(amount float64) error
}

// Implementações concretas
type CreditCardProcessor struct{}

func (p *CreditCardProcessor) ProcessPayment(amount float64) error {
    // Implementação
}

type PayPalProcessor struct{}

func (p *PayPalProcessor) ProcessPayment(amount float64) error {
    // Implementação
}

// Service usa a interface
type PaymentService struct {
    processor PaymentProcessor
}

func NewPaymentService(processor PaymentProcessor) *PaymentService {
    return &PaymentService{processor: processor}
}
```

### L - Liskov Substitution

Tipos filhas podem substituir a classe pai sem quebrar o funcionamento.

```go
// BaseError pode ser substituído por qualquer erro específico
type Error interface {
    error
    HTTPCode() int
    Message() string
}

// Todos os erros específicos implementam a interface
type NotFoundError struct {
    *BaseError
}

type ValidationError struct {
    *BaseError
}

// Podem ser usados indistintamente
func handleError(err Error) {
    log.Error(err.Message())
    return err.HTTPCode()
}
```

### I - Interface Segregation

Interfaces são criadas específicas para o contexto, evitando contratos muito grandes e genéricos.

```go
// ❌ Errado: interface muito grande
type UserRepository interface {
    Create(ctx context.Context, user *User) (*User, error)
    FindByID(ctx context.Context, id int64) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) (*User, error)
    Delete(ctx context.Context, id int64) error
    FindAll(ctx context.Context) ([]*User, error)
    FindByOrganization(ctx context.Context, orgID int64) ([]*User, error)
    Count(ctx context.Context) (int64, error)
    // ... muitas outras operações
}

// ✅ Correto: interfaces segregadas
type UserReader interface {
    FindByID(ctx context.Context, id int64) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    FindAll(ctx context.Context) ([]*User, error)
}

type UserWriter interface {
    Create(ctx context.Context, user *User) (*User, error)
    Update(ctx context.Context, user *User) (*User, error)
    Delete(ctx context.Context, id int64) error
}

type UserRepository interface {
    UserReader
    UserWriter
}
```

### D - Dependency Inversion

Sempre usamos injeção de dependência para manter baixo acoplamento entre classes e módulos.

```go
// ❌ Errado: AuthService acoplando diretamente no Repository
type AuthService struct {
    repo *AccountRepository
}

func (s *AuthService) ValidateUser(email string) (*Account, error) {
    return s.repo.FindByEmail(email)
}

// ✅ Correto: AuthService depende de AccountService
type AuthService struct {
    accountService AccountService
}

func NewAuthService(accountService AccountService) *AuthService {
    return &AuthService{
        accountService: accountService,
    }
}

func (s *AuthService) ValidateUser(ctx context.Context, email string) (*Account, error) {
    return s.accountService.GetByEmail(ctx, email)
}
```

## Mais Exemplos

### Uso de const

```go
// ❌ Errado: usar var sem necessidade
var MAX_USERS = 100
var eventName = "Click"

// ✅ Correto: use const sempre que o valor não muda
const MAX_USERS = 100
const EVENT_NAME = "Click"
```

### Funções em Callbacks

```go
// ❌ Errado: função anônima no map
func FormatUsers(users []User) []string {
    names := make([]string, len(users))
    for i, user := range users {
        names[i] = strings.ToUpper(user.Name)
    }
    return names
}

// ✅ Correto: função nomeada
func (s *UserService) formatUserName(user User) string {
    return strings.ToUpper(user.Name)
}

func (s *UserService) FormatUsers(users []User) []string {
    names := make([]string, len(users))
    for i, user := range users {
        names[i] = s.formatUserName(user)
    }
    return names
}
```

### Organização de Responsabilidades

```go
// ❌ Errado: handler faz tudo
func (h *AccountHandler) GetAccount(c *gin.Context) {
    id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
    
    var account Account
    h.db.Get(&account, "SELECT * FROM accounts WHERE id = $1", id)
    
    if account.ID == 0 {
        c.JSON(404, gin.H{"error": "not found"})
        return
    }
    
    c.JSON(200, gin.H{"id": account.ID, "email": account.Email})
}

// ✅ Correto: handler delega responsabilidades
func (h *AccountHandler) GetAccount(c *gin.Context) {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        c.Error(errors.NewValidationError("ID inválido"))
        return
    }
    
    account, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        c.Error(err)
        return
    }
    
    c.JSON(200, account)
}
```

### Padrão DTO de Entrada e Saída

```go
// ❌ Errado: validação no serviço
func (s *AccountService) CreateAccount(data map[string]interface{}) (*Account, error) {
    email := data["email"].(string)
    if !strings.Contains(email, "@") {
        return nil, errors.New("email inválido")
    }
    // lógica...
}

// ✅ Correto: validação no DTO de entrada
type CreateAccountInput struct {
    Email    string `json:"email" validate:"required,email"`
    Name     string `json:"name" validate:"required,max=100"`
}

func (i *CreateAccountInput) Validate() error {
    v := validator.New()
    return v.Struct(i)
}
```

### Uso de Time

```go
// ❌ Errado: trabalhando direto com Unix timestamp
now := time.Now().Unix()
expiration := now + 60*60

// ✅ Correto: usando time.Time
now := time.Now()
expiration := now.Add(1 * time.Hour)
```

### Aplicação de Dependency Inversion

```go
// ❌ Errado: AuthService acoplando diretamente no Repository
type AuthService struct {
    repo *AccountRepository
}

// ✅ Correto: AuthService depende de AccountService
type AuthService struct {
    accountService AccountService
}
```

### Constantes Globais

```go
// ❌ Errado
const maxUsers = 100

// ✅ Correto
const MAX_USERS = 100
```

## Observações

1. **Context**: Sempre passe `context.Context` como primeiro parâmetro em operações assíncronas
2. **Interfaces**: Use interfaces para desacoplar dependências
3. **Testes**: Código seguindo SOLID é mais fácil de testar
4. **Manutenção**: Código limpo é mais fácil de manter
5. **Legibilidade**: Código legível é mais fácil de entender

