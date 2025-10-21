# Estrutura do Projeto - – Incident Commander

## Descrição
Este documento descreve os padrões de organização de pastas e arquivos adotados no backend em Go, garantindo consistência, escalabilidade e alinhamento com as boas práticas dos princípios SOLID.

## Convenções de Nomenclatura

### Arquivos e Pastas
- Use **kebab-case** para nomear arquivos e pastas
- Os arquivos possuem o tipo especificado após o ponto: `nome-do-arquivo.tipo.go`

### Exemplos:
- `user-address.service.go` → Serviço
- `users.handler.go` → Handler
- `create-user.input.go` → DTO de entrada
- `user.output.go` → DTO de saída
- `auth.middleware.go` → Middleware

### Tipos comuns:
- `.handler.go` → Handlers HTTP (Controllers)
- `.service.go` → Serviços (Lógica de negócio)
- `.repository.go` → Repositórios (Acesso a dados)
- `.input.go` → DTOs de entrada
- `.output.go` → DTOs de saída
- `.error.go` → Classes de erro
- `.middleware.go` → Middlewares
- `.config.go` → Configurações
- `.helper.go` → Funções auxiliares

## Estrutura Geral

```
backend/
├── cmd/
│   ├── main.go              # Ponto de entrada da aplicação
│   ├── app.go               # Configuração e inicialização da aplicação
│   ├── router.go            # Configuração de rotas globais
│   └── validate.go          # Validação das variáveis de ambiente
├── internal/
│   └── modules/             # Módulos de negócio
│       ├── account/         # Exemplo: módulo account
│       │   ├── account.handler.go
│       │   ├── account.service.go
│       │   ├── account.repository.go
│       │   ├── dtos/        # DTOs de entrada e saída
│       │   │   ├── create-account.input.go
│       │   │   ├── login.input.go
│       │   │   └── account.output.go
│       │   ├── helpers/     # Helpers específicos do módulo
│       │   │   └── account.helper.go
│       │   └── errors/      # Erros específicos do módulo
│       │       └── account.error.go
│       └── incident/        # Exemplo: módulo incident
│           └── ...
└── pkg/
    ├── config/              # Configurações e variáveis de ambiente
    │   └── config.go
    ├── database/            # Configuração do banco de dados
    │   └── postgres.go
    ├── middleware/          # Middlewares globais
    │   ├── auth.middleware.go
    │   ├── logger.middleware.go
    │   ├── cors.middleware.go
    │   └── recovery.middleware.go
    ├── errors/              # Classes de erro globais
    │   ├── base.error.go
    │   ├── unauthorized.error.go
    │   ├── not-found.error.go
    │   └── validation.error.go
    └── helpers/             # Funções utilitárias globais
        ├── validator.helper.go
        ├── date.helper.go
        └── crypto.helper.go
```

## Estrutura dos Módulos

Cada módulo dentro de `internal/modules` representa uma unidade de negócio ou um agregado do domínio.

### Regras
- Se uma tabela é independente, cria-se um módulo específico (ex: `account`)
- Se existem múltiplas tabelas relacionadas a uma entidade principal, cria-se apenas um módulo principal

### Estrutura típica de um módulo

```
internal/modules/account/
├── account.handler.go       # Handlers HTTP (rotas)
├── account.service.go       # Lógica de negócio
├── account.repository.go    # Acesso ao banco de dados
├── dtos/                    # DTOs de entrada e saída
│   ├── create-account.input.go
│   ├── login.input.go
│   └── account.output.go
├── helpers/                 # Helpers específicos do módulo
│   └── account.helper.go
└── errors/                  # Erros específicos do módulo
    └── account.error.go
```

## Estrutura dos Pacotes (pkg/)

Os pacotes em `pkg/` contêm código reutilizável e não específico de um módulo de negócio.

### config/
Configurações da aplicação, variáveis de ambiente, e validação de configuração.

### database/
Configuração e gerenciamento de conexões com o banco de dados.

### middleware/
Middlewares globais aplicados em todas as rotas ou grupos de rotas.

### errors/
Classes de erro base e erros globais reutilizáveis.

### helpers/
Funções utilitárias puras sem dependências de contexto específico.

## Boas Práticas

1. **Separação de Responsabilidades**: Cada arquivo deve ter uma única responsabilidade
2. **Injeção de Dependências**: Use interfaces e structs para injeção de dependências
3. **Testabilidade**: Estrutura deve facilitar testes unitários e de integração
4. **Escalabilidade**: Estrutura deve suportar crescimento do projeto
5. **Consistência**: Sempre seguir os padrões de nomenclatura definidos

## Convenções de Código Go

### Nomenclatura
- **Pacotes**: lowercase, uma palavra
- **Estruturas**: PascalCase (exportadas) ou camelCase (privadas)
- **Funções**: PascalCase (exportadas) ou camelCase (privadas)
- **Variáveis**: camelCase
- **Constantes**: UPPER_SNAKE_CASE ou PascalCase
- **Interfaces**: PascalCase, geralmente terminam com "er" (ex: `Validator`, `Reader`)

### Exemplo de estrutura de arquivo

```go
package account

import (
    "context"
    "errors"
)

// Account representa a entidade account
type Account struct {
    ID        int64     `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    Name      string    `json:"name" db:"name"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateAccountInput representa os dados de entrada para criação de conta
type CreateAccountInput struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Name     string `json:"name" validate:"required"`
}

// AccountOutput representa os dados de saída da API
type AccountOutput struct {
    ID    int64  `json:"id"`
    Email string `json:"email"`
    Name  string `json:"name"`
}

// AccountService define os métodos de negócio para account
type AccountService interface {
    CreateAccount(ctx context.Context, input CreateAccountInput) (*AccountOutput, error)
    GetByEmail(ctx context.Context, email string) (*Account, error)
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
```

## Observações Importantes

1. **Variáveis de Ambiente**: Use o pacote `config` para gerenciar variáveis de ambiente de forma segura
2. **Vaults de Cloud**: O pacote `config` deve suportar leitura de secrets de vaults (AWS Secrets Manager, HashiCorp Vault, etc)
3. **Docker**: Estrutura deve facilitar containerização com Docker
4. **Logs**: Use logging estruturado (zerolog, logrus, etc)
5. **Testes**: Cada módulo deve ter testes unitários e de integração

