# Convenções de Nomenclatura - – Incident Commander

## Descrição
Este documento define os padrões de nomenclatura utilizados no backend em Go, garantindo consistência entre o banco de dados (PostgreSQL), o código Go e as APIs.

## Convenções de Nomenclatura

### Banco de Dados (PostgreSQL)

#### Tabelas
- **Padrão**: `snake_case` e sempre no **plural**
- **Exemplos**: 
  - `users`
  - `accounts`
  - `customer_import_errors`
  - `incident_comments`

#### Colunas
- **Padrão**: `snake_case`
- **Exemplos**:
  - `created_at`
  - `updated_at`
  - `organization_id`
  - `user_email`

#### Enums
- **Padrão**: `snake_case`
- **Exemplos**:
  - `customer_registration_status`
  - `incident_status`
  - `account_type`

#### Chaves Primárias
- **Padrão**: Sempre `id`
- **Tipo**: `BIGSERIAL` ou `UUID`

#### Chaves Estrangeiras
- **Padrão**: `<referenced_table>_id`
- **Exemplos**:
  - `organization_id`
  - `user_id`
  - `incident_id`

### Código Go

#### Estruturas (Structs)
- **Padrão**: `PascalCase` (singular)
- **Exemplos**:
  - `User`
  - `Account`
  - `CustomerImportError`
  - `IncidentComment`

#### Propriedades de Structs
- **Padrão**: `PascalCase` para exportadas, `camelCase` para privadas
- **Tags**: Use `db` para mapeamento com banco de dados, `json` para APIs
- **Exemplos**:
```go
type User struct {
    ID        int64     `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
```

#### Enums
- **Padrão**: `PascalCase` para o tipo, `PascalCase` para valores
- **Exemplo**:
```go
type IncidentStatus string

const (
    IncidentStatusOpen       IncidentStatus = "open"
    IncidentStatusInProgress IncidentStatus = "in_progress"
    IncidentStatusResolved   IncidentStatus = "resolved"
    IncidentStatusClosed     IncidentStatus = "closed"
)
```

#### Funções
- **Padrão**: `PascalCase` para exportadas, `camelCase` para privadas
- **Exemplos**:
  - `CreateUser` (exportada)
  - `validateEmail` (privada)

#### Variáveis
- **Padrão**: `camelCase`
- **Exemplos**:
  - `userID`
  - `emailAddress`
  - `createdAt`

#### Constantes
- **Padrão**: `UPPER_SNAKE_CASE`
- **Exemplos**:
  - `MAX_RETRY_ATTEMPTS`
  - `DEFAULT_TIMEOUT`
  - `JWT_SECRET_KEY`

#### Interfaces
- **Padrão**: `PascalCase`, geralmente terminam com "er"
- **Exemplos**:
  - `Validator`
  - `Reader`
  - `Writer`
  - `AccountService`

#### Pacotes
- **Padrão**: `lowercase`, uma palavra
- **Exemplos**:
  - `account`
  - `incident`
  - `auth`
  - `middleware`

### APIs (JSON)

#### Request/Response
- **Padrão**: `snake_case` para todos os campos JSON
- **Exemplo**:
```go
type CreateAccountInput struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Name     string `json:"name" validate:"required"`
}

type AccountOutput struct {
    ID        int64     `json:"id"`
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    CreatedAt time.Time `json:"created_at"`
}
```

#### Query Parameters
- **Padrão**: `snake_case`
- **Exemplos**:
  - `?page=1&per_page=10`
  - `?created_at_from=2024-01-01`
  - `?status=open`

#### Headers
- **Padrão**: `PascalCase` com hífen (padrão HTTP)
- **Exemplos**:
  - `Authorization`
  - `Content-Type`
  - `X-Request-ID`

## Mapeamento entre Banco e Código

### Usando sqlx

O `sqlx` permite mapear colunas `snake_case` do banco para campos `PascalCase` no código usando tags `db`:

```go
type User struct {
    ID        int64     `db:"id"`
    Email     string    `db:"email"`
    Name      string    `db:"name"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}
```

### Exemplo de Query

```go
const query = `
    SELECT 
        id,
        email,
        name,
        created_at,
        updated_at
    FROM users
    WHERE id = $1
`

var user User
err := db.Get(&user, query, userID)
```

## Exemplos Completos

### Tabela Simples

**PostgreSQL:**
```sql
CREATE TABLE accounts (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP(6) DEFAULT NOW(),
    updated_at TIMESTAMP(6)
);
```

**Go:**
```go
package account

type Account struct {
    ID           int64     `json:"id" db:"id"`
    Email        string    `json:"email" db:"email"`
    Name         string    `json:"name" db:"name"`
    PasswordHash string    `json:"-" db:"password_hash"` // - para não expor em JSON
    IsActive     bool      `json:"is_active" db:"is_active"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}
```

### Relacionamento

**PostgreSQL:**
```sql
CREATE TABLE incidents (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMP(6) DEFAULT NOW(),
    updated_at TIMESTAMP(6)
);

CREATE TABLE incident_comments (
    id BIGSERIAL PRIMARY KEY,
    incident_id BIGINT NOT NULL REFERENCES incidents(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    created_at TIMESTAMP(6) DEFAULT NOW()
);
```

**Go:**
```go
package incident

type Incident struct {
    ID          int64          `json:"id" db:"id"`
    Title       string         `json:"title" db:"title"`
    Description string         `json:"description" db:"description"`
    Status      IncidentStatus `json:"status" db:"status"`
    UserID      int64          `json:"user_id" db:"user_id"`
    CreatedAt   time.Time      `json:"created_at" db:"created_at"`
    UpdatedAt   *time.Time     `json:"updated_at,omitempty" db:"updated_at"`
}

type IncidentComment struct {
    ID         int64     `json:"id" db:"id"`
    IncidentID int64     `json:"incident_id" db:"incident_id"`
    UserID     int64     `json:"user_id" db:"user_id"`
    Content    string    `json:"content" db:"content"`
    CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
```

## Boas Práticas

### 1. Consistência
- Sempre respeitar os padrões de nomenclatura definidos
- Manter consistência entre banco de dados e código

### 2. Nullable vs Not Null
- Use ponteiros para campos nullable: `*string`, `*time.Time`
- Use `omitempty` na tag JSON para omitir campos vazios

### 3. Campos Sensíveis
- Use `json:"-"` para campos que não devem ser expostos em APIs (senhas, tokens, etc)

### 4. Timestamps
- Sempre incluir `created_at` e `updated_at`
- Use `TIMESTAMP(6)` no PostgreSQL para precisão de microsegundos

### 5. Soft Delete
- Quando aplicável, use campo `deleted_at` (timestamp nullable)

### 6. Enums
- Use tipos customizados em Go para enums
- Valide no banco de dados com CHECK constraints

## Exemplo de Validação de Enum

**PostgreSQL:**
```sql
CREATE TYPE incident_status AS ENUM ('open', 'in_progress', 'resolved', 'closed');

ALTER TABLE incidents 
    ADD CONSTRAINT incidents_status_check 
    CHECK (status IN ('open', 'in_progress', 'resolved', 'closed'));
```

**Go:**
```go
type IncidentStatus string

const (
    IncidentStatusOpen       IncidentStatus = "open"
    IncidentStatusInProgress IncidentStatus = "in_progress"
    IncidentStatusResolved   IncidentStatus = "resolved"
    IncidentStatusClosed     IncidentStatus = "closed"
)

func (s IncidentStatus) IsValid() bool {
    switch s {
    case IncidentStatusOpen, IncidentStatusInProgress, IncidentStatusResolved, IncidentStatusClosed:
        return true
    default:
        return false
    }
}
```

