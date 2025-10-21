# Guia de Roteamento - React Router v6

Este projeto utiliza **React Router v6** com recursos modernos de data loading (loaders), que são as bases do futuro React Router v7.

## 📁 Estrutura de Pastas

```
src/
├── router/
│   └── index.tsx              # Configuração central do router
├── layouts/
│   ├── Layout.tsx             # Layout principal com header/nav/footer
│   └── Layout.scss
├── pages/
│   ├── login/
│   │   ├── LoginPage.tsx
│   │   └── LoginPage.scss
│   ├── dashboard/
│   │   ├── DashboardPage.tsx
│   │   └── DashboardPage.scss
│   ├── incident/
│   │   ├── IncidentListPage.tsx
│   │   ├── IncidentListPage.scss
│   │   ├── IncidentDetailPage.tsx
│   │   └── IncidentDetailPage.scss
│   └── error/
│       ├── ErrorPage.tsx
│       └── ErrorPage.scss
└── main.tsx                   # Entry point da aplicação
```

## 🚀 Recursos Implementados

### 1. **Data Loading com Loaders**
Cada rota pode ter um `loader` que carrega dados antes de renderizar o componente:

```tsx
{
  path: 'incidents/:id',
  element: <IncidentDetailPage />,
  loader: async ({ params }) => {
    const incident = await fetchIncident(params.id);
    return { incident };
  },
}
```

No componente, use `useLoaderData()`:
```tsx
export function IncidentDetailPage() {
  const { incident } = useLoaderData() as IncidentDetailLoaderData;
  return <div>{incident.title}</div>;
}
```

### 2. **Error Boundaries**
Tratamento de erros em nível de rota:

```tsx
{
  path: '/',
  element: <Layout />,
  errorElement: <ErrorPage />, // Página de erro
  children: [...]
}
```

### 3. **Rotas Aninhadas**
Estrutura hierárquica de rotas:

```tsx
{
  path: 'incidents',
  children: [
    { index: true, element: <IncidentListPage /> },
    { path: ':id', element: <IncidentDetailPage /> }
  ]
}
```

### 4. **Layouts Compartilhados**
O componente `Layout` usa `<Outlet />` para renderizar rotas filhas:

```tsx
export function Layout() {
  return (
    <div className="layout">
      <header>...</header>
      <main>
        <Outlet /> {/* Rotas filhas renderizam aqui */}
      </main>
      <footer>...</footer>
    </div>
  );
}
```

### 5. **Navegação**
Use `Link` para navegação declarativa:

```tsx
import { Link } from 'react-router-dom';

<Link to="/incidents">Ver Incidents</Link>
```

Use `useNavigate` para navegação programática:

```tsx
import { useNavigate } from 'react-router-dom';

const navigate = useNavigate();
navigate('/login');
```

### 6. **Parâmetros de Rota**
Acesse parâmetros com `useParams()`:

```tsx
import { useParams } from 'react-router-dom';

export function IncidentDetailPage() {
  const { id } = useParams();
  return <div>Incident ID: {id}</div>;
}
```

## 🎨 CSS Reset

O projeto inclui um **CSS Reset Moderno** no arquivo `src/index.scss` que:
- Remove margens e paddings padrão
- Define `box-sizing: border-box` globalmente
- Reseta estilos de formulários
- Define fontes e cores padrão

## 📝 Como Adicionar Novas Rotas

### 1. Criar o componente da página:

```tsx
// src/pages/users/UsersPage.tsx
export function UsersPage() {
  return <div>Users Page</div>;
}
```

### 2. Adicionar a rota no router:

```tsx
// src/router/index.tsx
import { UsersPage } from '../pages/users/UsersPage';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout />,
    children: [
      // ... outras rotas
      {
        path: 'users',
        element: <UsersPage />,
        loader: async () => {
          const users = await fetchUsers();
          return { users };
        },
      },
    ],
  },
]);
```

### 3. Adicionar link na navegação (opcional):

```tsx
// src/layouts/Layout.tsx
<Link to="/users">Usuários</Link>
```

## 🔄 Migração Futura para React Router v7

Quando o React Router v7 estiver estável, a migração será simples:

1. **Instalar**: `npm install react-router@7`
2. **File-based routing**: Mover rotas para estrutura de arquivos
3. **Loaders**: Já estão implementados (compatível com v7)
4. **Actions**: Adicionar para mutations (POST, PUT, DELETE)

## 🧪 Testando

```bash
npm run dev
```

Acesse:
- `/` - Dashboard
- `/login` - Página de login
- `/incidents` - Lista de incidents
- `/incidents/:id` - Detalhes do incident

## 📚 Documentação

- [React Router v6 Docs](https://reactrouter.com/en/main)
- [React Router v7 (Future)](https://reactrouter.com/en/main/start/future)

## ⚠️ Observações Importantes

1. **TypeScript**: Todos os loaders e componentes são tipados
2. **Snake_case**: APIs devem retornar dados em snake_case (conforme suas regras)
3. **Error Handling**: Sempre trate erros nos loaders
4. **Loading States**: Use Suspense ou estados de loading nos componentes
5. **SEO**: Para SSR, considere migrar para Next.js ou Remix no futuro

## 🎯 Próximos Passos

- [ ] Implementar autenticação com rotas protegidas
- [ ] Adicionar React Query para cache de dados
- [ ] Implementar loading states e skeletons
- [ ] Adicionar testes com React Testing Library
- [ ] Configurar lazy loading de rotas

