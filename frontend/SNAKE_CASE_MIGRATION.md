# Migração para Snake Case e Separação de Tipos

## Resumo das Mudanças

Este documento descreve as mudanças realizadas para garantir que **todos os atributos** sigam o padrão **snake_case** e que os tipos sejam separados por tela.

## 1. Separação de Tipos por Tela

### Antes
```
src/
  types/
    incident.ts (todos os tipos de incidentes)
```

### Depois
```
src/
  pages/
    login/
      types/
        login.ts (tipos específicos de login)
    incident/
      types/
        incident.ts (tipos específicos de incidentes)
    dashboard/
      types/
        dashboard.ts (tipos específicos de dashboard)
```

## 2. Padrão Snake Case

### ✅ Atributos em Snake Case

Todos os atributos de interfaces, DTOs, responses e query params estão em **snake_case**:

```typescript
// ✅ CORRETO
export interface Incident {
  id: string;
  title: string;
  description: string;
  status: IncidentStatus;
  priority: IncidentPriority;
  created_at: string;        // snake_case
  updated_at: string;        // snake_case
  created_by: string;        // snake_case
  assigned_to?: string;      // snake_case
  is_read?: boolean;         // snake_case
}

export interface IncidentListResponse {
  incidents: Incident[];
  total: number;
  page: number;
  per_page: number;          // snake_case
  total_pages: number;       // snake_case
}

export interface CreateIncidentRequest {
  title: string;
  description: string;
  priority: IncidentPriority;
}
```

## 3. Estrutura de Arquivos

### Login (`/pages/login/`)
```
login/
  types/
    login.ts              # LoginCredentials, LoginResponse
  services/
    loginService.ts       # authenticate, validateCredentials
  helpers.ts              # getWelcomeMessage
  fragments/
    LoginForm/
      LoginForm.tsx
      LoginForm.scss
  LoginPage.tsx
  LoginPage.scss
```

### Incident (`/pages/incident/`)
```
incident/
  types/
    incident.ts           # Incident, IncidentComment, IncidentFilters, etc.
  services/
    incidentService.ts    # getIncidents, createIncident, etc.
  mocks/
    incidentMocks.ts      # mockIncidents, mockComments
  fragments/
    CreateIncidentModal/
    UpdateStatusModal/
    AddCommentForm/
    CommentsSection/
    IncidentFilters/
    IncidentTable/
    IncidentInfo/
  IncidentListPage.tsx
  IncidentDetailPage.tsx
```

### Dashboard (`/pages/dashboard/`)
```
dashboard/
  types/
    dashboard.ts          # DashboardStats, DashboardLoaderData
  DashboardPage.tsx
  DashboardPage.scss
```

## 4. Convenções de Nomenclatura

### ✅ CORRETO
- **Atributos de models, DTOs, responses**: `snake_case`
  - `created_at`, `updated_at`, `created_by`, `assigned_to`, `is_read`
- **Nomes de variáveis e funções**: `camelCase`
  - `loadIncidents`, `handleSubmit`, `isLoading`
- **Classes, componentes e DTOs**: `PascalCase`
  - `Incident`, `LoginForm`, `CreateIncidentRequest`
- **Constantes globais**: `UPPER_SNAKE_CASE`
  - `API_BASE_URL`, `MAX_RETRY_ATTEMPTS`

## 5. Comunicação com API

### Request (Frontend → Backend)
```typescript
// ✅ CORRETO - Frontend envia em snake_case
const payload = {
  title: "Falha na API",
  description: "Descrição do problema",
  priority: "high"
};

await createIncident(payload);
```

### Response (Backend → Frontend)
```typescript
// ✅ CORRETO - Backend retorna em snake_case
{
  id: "1",
  title: "Falha na API",
  description: "Descrição do problema",
  status: "open",
  priority: "high",
  created_at: "2024-01-15T10:30:00Z",
  updated_at: "2024-01-15T10:30:00Z",
  created_by: "user@example.com",
  assigned_to: "dev@example.com",
  is_read: false
}
```

## 6. Arquivos Atualizados

### Tipos
- ✅ `src/pages/login/types/login.ts` (NOVO)
- ✅ `src/pages/incident/types/incident.ts` (NOVO)
- ✅ `src/pages/dashboard/types/dashboard.ts` (NOVO)
- ❌ `src/types/incident.ts` (DELETADO)

### Services
- ✅ `src/pages/login/services/loginService.ts`
- ✅ `src/pages/incident/services/incidentService.ts`

### Components
- ✅ `src/pages/login/LoginPage.tsx`
- ✅ `src/pages/incident/IncidentListPage.tsx`
- ✅ `src/pages/incident/IncidentDetailPage.tsx`
- ✅ `src/pages/dashboard/DashboardPage.tsx`
- ✅ `src/components/Notifications/Notifications.tsx`

### Fragments
- ✅ `src/pages/incident/fragments/CreateIncidentModal/CreateIncidentModal.tsx`
- ✅ `src/pages/incident/fragments/UpdateStatusModal/UpdateStatusModal.tsx`
- ✅ `src/pages/incident/fragments/IncidentFilters/IncidentFilters.tsx`

## 7. Benefícios

1. **Consistência**: Todos os atributos seguem o mesmo padrão
2. **Organização**: Tipos separados por contexto/tela
3. **Manutenibilidade**: Fácil localizar e modificar tipos específicos
4. **Escalabilidade**: Estrutura preparada para crescimento do projeto
5. **Padrão de Mercado**: snake_case é o padrão mais comum para APIs REST

## 8. Próximos Passos

Quando integrar com o backend, garantir que:
- ✅ Frontend envie payloads em `snake_case`
- ✅ Backend retorne dados em `snake_case`
- ✅ Validações de schema (Joi/Zod) usem `snake_case`
- ✅ Documentação da API (Swagger) use `snake_case`

## 9. Exemplos de Uso

### Criar Incidente
```typescript
const newIncident: CreateIncidentRequest = {
  title: "Falha crítica no sistema",
  description: "Sistema indisponível",
  priority: "critical"
};

await createIncident(newIncident);
```

### Filtrar Incidentes
```typescript
const filters: IncidentFilters = {
  status: "open",
  priority: "high",
  start_date: "2024-01-01",
  end_date: "2024-01-31"
};

const { incidents } = await getIncidents(filters, 1, 10);
```

### Atualizar Status
```typescript
const updateData: UpdateIncidentStatusRequest = {
  status: "in_progress"
};

await updateIncidentStatus(incidentId, updateData);
```

