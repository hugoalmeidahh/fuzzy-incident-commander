# Incident Commander - Frontend

Sistema de Gerenciamento de Incidentes desenvolvido com React, TypeScript e BLIP Design System.

## 🏗️ Arquitetura

### Estrutura de Pastas

```
src/
├── components/              # Componentes globais reutilizáveis
├── helpers/                 # Helpers globais
│   ├── dateHelpers.ts      # Manipulação de datas
│   ├── formatHelpers.ts    # Formatação de dados
│   ├── validationHelpers.ts # Validações
│   └── index.ts            # Exporta todos os helpers
├── layouts/                 # Layouts da aplicação
│   └── Layout.tsx          # Layout principal (header, footer)
├── pages/                   # Páginas da aplicação
│   └── login/              # Página de login
│       ├── LoginPage.tsx   # Página principal
│       ├── LoginPage.scss  # Estilos da página
│       ├── fragments/      # Componentes únicos do login
│       │   └── LoginForm/  # Formulário de login
│       │       ├── LoginForm.tsx
│       │       ├── LoginForm.scss
│       │       └── index.ts
│       ├── services/       # Lógica de negócio e API
│       │   └── loginService.ts
│       └── helpers.ts      # Funções utilitárias específicas
├── router/                  # Configuração de rotas
│   └── index.tsx           # React Router v7
├── styles/                  # Estilos globais
│   └── _global.scss        # Variáveis e imports do blip-ds
├── index.scss              # Estilos globais da aplicação
└── main.tsx                # Entry point da aplicação
```

## 📦 Tecnologias

- **React 19** - Biblioteca para construção de interfaces
- **TypeScript** - Tipagem estática
- **React Router v7** - Roteamento
- **BLIP Design System** - Componentes UI
- **Sass/SCSS** - Estilização
- **Vite** - Build tool

## 🎨 BLIP Design System

O projeto utiliza o [BLIP Design System](https://github.com/takenet/blip-ds) da Take.

### Importação de Componentes

```typescript
import { BdsButton, BdsInput, BdsCard } from "blip-ds/dist/blip-ds-react";
```

### Componentes Disponíveis

- **Formulários**: `BdsInput`, `BdsInputPassword`, `BdsSelect`, `BdsDatepicker`
- **Botões**: `BdsButton`, `BdsButtonIcon`
- **Cards**: `BdsCard`, `BdsCardHeader`, `BdsCardBody`
- **Tabelas**: `BdsTable`, `BdsDataTable`
- **Feedback**: `BdsModal`, `BdsAlert`, `BdsToast`
- **Navegação**: `BdsNavbar`, `BdsBreadcrumb`
- **Status**: `BdsChip`, `BdsBadge`

## 🚀 Como Executar

```bash
# Instalar dependências
npm install

# Executar em modo desenvolvimento
npm run dev

# Build para produção
npm run build

# Preview da build
npm run preview
```

## 📝 Padrões de Código

### Convenções de Nomenclatura

- **snake_case**: Atributos de models, DTOs, responses, query params
- **camelCase**: Variáveis (const/let) e funções
- **PascalCase**: Classes, componentes e DTOs
- **UPPER_SNAKE_CASE**: Constantes globais

### Estrutura de Componentes

```typescript
// Componente sem lógica de negócio
export function MyComponent({ prop1, prop2 }: MyComponentProps) {
  // Apenas lógica de apresentação
  return <div>...</div>;
}
```

### Services

```typescript
// services/myService.ts
export async function myFunction() {
  // Lógica de negócio e chamadas de API
}
```

### Helpers

```typescript
// helpers.ts (específico da página)
export function specificHelper() {
  // Função utilitária específica
}

// helpers/globalHelpers.ts (global)
export function globalHelper() {
  // Função utilitária reutilizável
}
```

## 🔐 Autenticação

Atualmente, o sistema utiliza autenticação simulada para desenvolvimento.

### Login Service

```typescript
import { authenticate, saveAuthToken } from "./services/loginService";

const response = await authenticate({ email, password });
if (response.success) {
  saveAuthToken(response.token);
}
```

## 📚 Rotas

- `/` - Redireciona para `/login`
- `/login` - Página de login (sem layout)
- `/dashboard` - Dashboard principal (com layout)
- `/incidents` - Listagem de incidentes (com layout)
- `/incidents/:id` - Detalhes do incidente (com layout)

## 🎯 Próximos Passos

- [ ] Implementar listagem de incidentes com filtros
- [ ] Criar modal de novo incidente
- [ ] Implementar detalhes do incidente com comentários
- [ ] Adicionar loading states e feedback visual
- [ ] Implementar paginação
- [ ] Adicionar testes unitários

## 📄 Licença

ISC
