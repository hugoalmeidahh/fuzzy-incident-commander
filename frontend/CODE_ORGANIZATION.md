# 📁 Organização do Código

## 🎯 Princípios

### 1. **Separation of Concerns**
Cada arquivo tem uma responsabilidade única e bem definida.

### 2. **Single Responsibility Principle (SRP)**
Cada função/classe deve fazer apenas uma coisa.

### 3. **DRY (Don't Repeat Yourself)**
Evitar duplicação de código.

### 4. **Clean Code**
Código legível, manutenível e testável.

---

## 📂 Estrutura de Pastas

```
src/
├── components/          # Componentes reutilizáveis globais
│   ├── ErrorBoundary/
│   ├── Modal/
│   └── Notifications/
│
├── hooks/              # Hooks customizados reutilizáveis
│   └── useErrorHandler.ts
│
├── errors/             # Exceções customizadas
│   ├── BaseError.ts
│   ├── NotFoundError.ts
│   ├── ValidationError.ts
│   └── ...
│
├── utils/              # Utilitários globais
│   └── errorHandler.ts
│
├── types/              # Tipos TypeScript globais
│   └── incident.ts
│
├── styles/             # Estilos globais
│   └── _global.scss
│
├── layouts/            # Layouts da aplicação
│   ├── Layout.tsx
│   └── Layout.scss
│
├── pages/              # Páginas da aplicação
│   ├── login/
│   │   ├── LoginPage.tsx
│   │   ├── LoginPage.scss
│   │   ├── fragments/          # Componentes únicos desta página
│   │   │   └── LoginForm/
│   │   │       ├── LoginForm.tsx
│   │   │       └── LoginForm.scss
│   │   ├── services/           # Lógica de negócio desta página
│   │   │   └── loginService.ts
│   │   └── helpers.ts          # Funções auxiliares desta página
│   │
│   ├── dashboard/
│   │   ├── DashboardPage.tsx
│   │   └── DashboardPage.scss
│   │
│   └── incident/
│       ├── IncidentListPage.tsx
│       ├── IncidentDetailPage.tsx
│       ├── fragments/          # Componentes únicos desta página
│       │   ├── IncidentTable/
│       │   ├── IncidentFilters/
│       │   ├── CreateIncidentModal/
│       │   └── ...
│       ├── services/           # Lógica de negócio desta página
│       │   └── incidentService.ts
│       ├── mocks/              # Dados mockados
│       │   └── incidentMocks.ts
│       └── helpers.ts          # Funções auxiliares desta página
│
└── router/             # Configuração de rotas
    └── index.tsx
```

---

## 🎨 Padrões de Organização

### **Por Página (Recomendado)**

```
pages/incident/
├── IncidentListPage.tsx        # Página principal
├── IncidentListPage.scss
├── fragments/                  # Componentes únicos desta página
│   ├── IncidentTable/
│   │   ├── IncidentTable.tsx
│   │   └── IncidentTable.scss
│   └── IncidentFilters/
│       ├── IncidentFilters.tsx
│       └── IncidentFilters.scss
├── services/                   # Lógica de negócio
│   └── incidentService.ts
├── mocks/                      # Dados mockados
│   └── incidentMocks.ts
└── helpers.ts                  # Funções auxiliares
```

**Quando usar:**
- Componentes são específicos de uma página
- Lógica de negócio é específica da página
- Fácil de encontrar código relacionado

---

## 🔧 Convenções de Arquivos

### **Componentes**
```
MyComponent/
├── MyComponent.tsx       # Componente principal
├── MyComponent.scss      # Estilos do componente
├── MyComponent.test.tsx  # Testes (opcional)
└── index.ts              # Exportação (opcional)
```

### **Services**
```
services/
├── incidentService.ts    # Serviço principal
├── incidentMocks.ts      # Dados mockados
└── index.ts              # Exportações
```

### **Helpers**
```
helpers/
├── dateHelpers.ts        # Funções de data
├── stringHelpers.ts      # Funções de string
└── index.ts              # Exportações
```

---

## 📏 Regras de Tamanho

### **Funções**
- ✅ **Ideal**: < 50 linhas
- ⚠️ **Aceitável**: < 100 linhas
- ❌ **Refatorar**: > 100 linhas

### **Arquivos**
- ✅ **Ideal**: < 300 linhas
- ⚠️ **Aceitável**: < 500 linhas
- ❌ **Refatorar**: > 500 linhas

### **Componentes**
- ✅ **Ideal**: < 150 linhas
- ⚠️ **Aceitável**: < 300 linhas
- ❌ **Refatorar**: > 300 linhas

---

## 🎯 Quando Fragmentar

### **Fragmentar Função Grande:**

```typescript
// ❌ Antes (função com 150+ linhas)
function processIncidentData(data: any) {
  // 50 linhas de validação
  // 50 linhas de transformação
  // 50 linhas de formatação
}

// ✅ Depois (funções menores)
function validateIncidentData(data: any) {
  // 30 linhas
}

function transformIncidentData(data: any) {
  // 30 linhas
}

function formatIncidentData(data: any) {
  // 30 linhas
}

function processIncidentData(data: any) {
  const validated = validateIncidentData(data);
  const transformed = transformIncidentData(validated);
  return formatIncidentData(transformed);
}
```

### **Fragmentar Arquivo Grande:**

```typescript
// ❌ Antes (arquivo com 800+ linhas)
// incidentService.ts (800 linhas)

// ✅ Depois (arquivos menores)
// incidentService.ts (200 linhas)
// incidentFilters.ts (150 linhas)
// incidentValidation.ts (150 linhas)
// incidentTransform.ts (150 linhas)
// incidentQueries.ts (150 linhas)
```

---

## 🔄 Padrões de Exportação

### **Named Exports (Recomendado)**

```typescript
// services/incidentService.ts
export async function getIncidents() { ... }
export async function getIncidentById() { ... }

// Uso
import { getIncidents, getIncidentById } from "./services/incidentService";
```

### **Default Export (Evitar)**

```typescript
// ❌ Não recomendado
export default class IncidentService { ... }

// Uso
import IncidentService from "./services/IncidentService";
```

### **Object Export (Para agrupamento)**

```typescript
// services/incidentService.ts
export async function getIncidents() { ... }
export async function getIncidentById() { ... }

export const incidentService = {
  getIncidents,
  getIncidentById,
};

// Uso
import { incidentService } from "./services/incidentService";
```

---

## 📊 Hierarquia de Organização

```
1. Global
   ├── components/      # Componentes usados em múltiplas páginas
   ├── hooks/           # Hooks customizados reutilizáveis
   ├── utils/           # Utilitários globais
   └── types/           # Tipos TypeScript globais

2. Page-Specific
   ├── fragments/       # Componentes únicos da página
   ├── services/        # Lógica de negócio da página
   ├── mocks/           # Dados mockados da página
   └── helpers.ts       # Funções auxiliares da página

3. Layout
   └── layouts/         # Layouts da aplicação
```

---

## ✅ Checklist de Organização

- [x] Mocks separados em arquivo próprio
- [x] Services organizados por responsabilidade
- [x] Fragments para componentes únicos
- [x] Helpers para funções auxiliares
- [x] Componentes globais em `components/`
- [x] Hooks customizados em `hooks/`
- [x] Tipos em `types/`
- [x] Utilitários em `utils/`
- [x] Exceções customizadas em `errors/`

---

## 🚀 Boas Práticas

### ✅ Faça

1. **Separe responsabilidades** - Cada arquivo uma responsabilidade
2. **Use fragments** - Para componentes únicos de uma página
3. **Use services** - Para lógica de negócio
4. **Use helpers** - Para funções auxiliares
5. **Separe mocks** - Dados mockados em arquivo próprio
6. **Mantenha funções pequenas** - < 100 linhas
7. **Use named exports** - Mais flexível

### ❌ Não Faça

1. **Não misture responsabilidades** - Mocks com lógica
2. **Não crie arquivos gigantes** - > 500 linhas
3. **Não duplique código** - Use helpers
4. **Não coloque tudo no mesmo arquivo** - Separe por responsabilidade
5. **Não use default exports** - Use named exports

---

## 📝 Exemplos

### **Exemplo 1: Página com Fragments**

```
pages/incident/
├── IncidentListPage.tsx           # Orquestra tudo
├── fragments/
│   ├── IncidentTable/             # Tabela de incidentes
│   ├── IncidentFilters/           # Filtros
│   ├── CreateIncidentModal/       # Modal de criação
│   └── UpdateStatusModal/         # Modal de atualização
├── services/
│   └── incidentService.ts         # Lógica de negócio
└── helpers.ts                     # Funções auxiliares
```

### **Exemplo 2: Service Fragmentado**

```
services/
├── incidentService.ts             # Funções principais
├── incidentFilters.ts             # Lógica de filtros
├── incidentValidation.ts          # Validações
└── incidentTransform.ts           # Transformações
```

---

## 🔗 Referências

- [Clean Code - Robert C. Martin](https://www.amazon.com.br/Clean-Code-Handbook-Software-Craftsmanship/dp/0132350882)
- [SOLID Principles](https://en.wikipedia.org/wiki/SOLID)
- [React File Structure](https://react.dev/learn/thinking-in-react)

