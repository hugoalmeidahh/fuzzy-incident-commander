# 🎯 Custom Exceptions - Guia de Uso

## 📚 Conceitos

### Custom Exceptions vs Error Boundary

| Aspecto | Custom Exceptions | Error Boundary |
|---------|------------------|----------------|
| **Quando usar** | Erros de lógica de negócio | Erros de renderização |
| **Exemplos** | API, validações, permissões | Componente quebrado |
| **Tratamento** | Try/Catch ou Handler | Automático |
| **UI** | Toast, mensagens inline | Fallback completo |

---

## 🏗️ Estrutura de Exceções

### BaseError (Classe Abstrata)
Todas as exceções customizadas herdam de `BaseError`.

```typescript
export abstract class BaseError extends Error {
  abstract statusCode: number;
  abstract message: string;
  public code: string;
  public timestamp: Date;
}
```

### Exceções Disponíveis

1. **NotFoundError** (404)
   - Recurso não encontrado
   - `throw new NotFoundError("Incident", "123")`

2. **ValidationError** (400)
   - Validação de dados
   - `throw new ValidationError("Email inválido", { field: "email" })`

3. **ApiError** (500)
   - Erros de API
   - `throw new ApiError("Falha ao conectar", 500)`

4. **UnauthorizedError** (401)
   - Não autenticado
   - `throw new UnauthorizedError("Sessão expirada")`

5. **ForbiddenError** (403)
   - Sem permissão
   - `throw new ForbiddenError("Acesso negado")`

---

## 🔧 Como Usar

### 1. Uso Básico

```typescript
import { NotFoundError } from "../errors";

function getIncident(id: string) {
  if (!incidents.find(i => i.id === id)) {
    throw new NotFoundError("Incident", id);
  }
}
```

### 2. Com Error Handler

```typescript
import { handleError } from "../utils/errorHandler";
import { NotFoundError } from "../errors";

try {
  const incident = await fetchIncident("123");
} catch (error) {
  handleError(error); // Tratamento centralizado
}
```

### 3. Validação de Formulário

```typescript
import { ValidationError } from "../errors";

function validateForm(data: any) {
  if (!data.email) {
    throw new ValidationError("Email é obrigatório", { field: "email" });
  }
  
  if (!data.email.includes("@")) {
    throw new ValidationError("Email inválido", { field: "email" });
  }
}
```

### 4. Tratamento de API

```typescript
import { ApiError } from "../errors";

async function fetchData() {
  const response = await fetch("/api/data");
  
  if (!response.ok) {
    throw ApiError.fromResponse(response);
  }
  
  return await response.json();
}
```

### 5. Em Componentes React

```typescript
import { useState } from "react";
import { NotFoundError } from "../errors";
import { handleError } from "../utils/errorHandler";

function IncidentDetail({ id }: { id: string }) {
  const [incident, setIncident] = useState(null);

  useEffect(() => {
    const loadIncident = async () => {
      try {
        const data = await fetchIncident(id);
        setIncident(data);
      } catch (error) {
        handleError(error);
      }
    };
    
    loadIncident();
  }, [id]);

  return <div>{/* ... */}</div>;
}
```

### 6. Com Hook useErrorHandler

```typescript
import { useErrorHandler } from "../hooks";
import { NotFoundError } from "../errors";

function MyComponent() {
  const handleError = useErrorHandler();

  const fetchData = async () => {
    try {
      const data = await fetchData();
      return data;
    } catch (error) {
      handleError(error);
    }
  };

  return <div>{/* ... */}</div>;
}
```

### 7. Com Wrapper withErrorHandling

```typescript
import { withErrorHandling } from "../utils/errorHandler";

const fetchIncidents = withErrorHandling(async () => {
  const response = await fetch("/api/incidents");
  
  if (!response.ok) {
    throw new ApiError("Falha ao buscar incidentes");
  }
  
  return await response.json();
});

// Uso
fetchIncidents().then(data => console.log(data));
```

---

## 📊 Fluxo de Tratamento

```
┌─────────────────────────────────────┐
│   Operação (API, Validação, etc)   │
└────────────┬────────────────────────┘
             │
             ▼
┌─────────────────────────────────────┐
│   Lança Custom Exception            │
│   throw new NotFoundError(...)      │
└────────────┬────────────────────────┘
             │
             ▼
┌─────────────────────────────────────┐
│   Catch no try/catch                │
│   catch (error) { ... }             │
└────────────┬────────────────────────┘
             │
             ▼
┌─────────────────────────────────────┐
│   handleError(error)                │
│   • Identifica tipo de erro         │
│   • Mostra toast/mensagem           │
│   • Log em desenvolvimento          │
│   • Envia para Sentry (TODO)        │
└─────────────────────────────────────┘
```

---

## 🎨 Integração com UI

### Toast Notifications (TODO)

```typescript
import { BdsToast } from "blip-ds/dist/blip-ds-react";

// No errorHandler.ts
const handleNotFoundError = (error: NotFoundError) => {
  BdsToast.show({
    type: "warning",
    message: error.getMessage(),
    duration: 5000,
  });
};
```

### Mensagens Inline

```typescript
function IncidentForm() {
  const [errors, setErrors] = useState({});

  const handleSubmit = async (data: any) => {
    try {
      await createIncident(data);
    } catch (error) {
      if (error instanceof ValidationError && error.field) {
        setErrors({ [error.field]: error.getMessage() });
      }
    }
  };

  return (
    <form>
      <input name="email" />
      {errors.email && <span>{errors.email}</span>}
    </form>
  );
}
```

---

## 🚀 Boas Práticas

### ✅ Faça

1. **Use Custom Exceptions** para erros esperados
2. **Use Error Boundary** para erros de renderização
3. **Trate erros** em camadas apropriadas
4. **Forneça contexto** nas mensagens de erro
5. **Use handleError** para tratamento centralizado
6. **Log erros** em desenvolvimento

### ❌ Não Faça

1. **Não use try/catch** para controle de fluxo
2. **Não ignore erros** silenciosamente
3. **Não use exceções** para lógica de negócio normal
4. **Não exponha detalhes** internos em produção
5. **Não crie exceções** genéricas demais

---

## 📝 Checklist

- [x] BaseError implementado
- [x] NotFoundError implementado
- [x] ValidationError implementado
- [x] ApiError implementado
- [x] UnauthorizedError implementado
- [x] ForbiddenError implementado
- [x] Error handler centralizado
- [x] Hook useErrorHandler atualizado
- [x] Wrapper withErrorHandling criado
- [ ] Integração com BdsToast (TODO)
- [ ] Integração com Sentry (TODO)
- [ ] Testes unitários (TODO)

---

## 🔗 Referências

- [TypeScript Error Handling](https://www.typescriptlang.org/docs/handbook/release-notes/typescript-2.0.html#non-null-assertion-operator)
- [Custom Errors in JavaScript](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error)
- [React Error Handling](https://react.dev/learn/escape-hatches)

