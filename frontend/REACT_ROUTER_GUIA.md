# 🚦 Guia Visual do React Router - Para Iniciantes

## 📖 O que é React Router?

React Router é como um **"GPS"** para sua aplicação web. Ele permite navegar entre diferentes "páginas" sem recarregar o navegador (SPA - Single Page Application).

---

## 🎯 Conceitos Básicos (Com Exemplos)

### 1️⃣ **Rotas (Routes)**

Rotas são os "endereços" da sua aplicação:

```
http://localhost:5173/              → Dashboard
http://localhost:5173/login         → Página de Login
http://localhost:5173/incidents     → Lista de Incidents
http://localhost:5173/incidents/123 → Detalhes do Incident 123
```

**Código:**
```tsx
export const router = createBrowserRouter([
  {
    path: "/",              // Rota raiz
    element: <Dashboard />,
  },
  {
    path: "/login",         // Rota de login
    element: <Login />,
  },
  {
    path: "/incidents/:id", // Rota com parâmetro dinâmico
    element: <IncidentDetail />,
  },
]);
```

---

### 2️⃣ **Layout (Estrutura Compartilhada)**

O Layout é como o "esqueleto" que se repete em todas as páginas:

```
┌─────────────────────────────────┐
│         HEADER (Menu)           │  ← Sempre aparece
├─────────────────────────────────┤
│                                 │
│      CONTEÚDO DA PÁGINA         │  ← Muda conforme a rota
│      (Outlet vai aqui)          │
│                                 │
├─────────────────────────────────┤
│         FOOTER                  │  ← Sempre aparece
└─────────────────────────────────┘
```

**Código:**
```tsx
export function Layout() {
  return (
    <div>
      <header>Menu de Navegação</header>
      
      <main>
        <Outlet /> {/* ← Aqui as páginas aparecem */}
      </main>
      
      <footer>Rodapé</footer>
    </div>
  );
}
```

---

### 3️⃣ **Outlet (Onde as Páginas Aparecem)**

O `<Outlet />` é como um "buraco" onde as páginas filhas são renderizadas.

**Exemplo Visual:**

```
Quando você acessa "/":
┌─────────────────┐
│     HEADER      │
├─────────────────┤
│   <Dashboard /> │  ← Outlet renderiza o Dashboard
├─────────────────┤
│     FOOTER      │
└─────────────────┘

Quando você acessa "/login":
┌─────────────────┐
│     HEADER      │
├─────────────────┤
│   <Login />     │  ← Outlet renderiza o Login
├─────────────────┤
│     FOOTER      │
└─────────────────┘
```

---

### 4️⃣ **Loaders (Carregamento de Dados)**

Loaders são funções que **carregam dados ANTES** de mostrar a página.

**Fluxo:**
```
1. Usuário clica em "Ver Incident 1"
   ↓
2. React Router chama o loader
   ↓
3. Loader busca dados da API
   ↓
4. Dados retornam
   ↓
5. Página é renderizada COM os dados
```

**Código:**
```tsx
// 1. Definir o loader na rota
{
  path: "/incidents/:id",
  element: <IncidentDetail />,
  loader: async ({ params }) => {
    // Buscar dados da API
    const incident = await fetchIncident(params.id);
    return { incident };
  },
}

// 2. Usar os dados no componente
export function IncidentDetail() {
  const { incident } = useLoaderData(); // ← Pega os dados
  return <div>{incident.title}</div>;
}
```

---

### 5️⃣ **useLoaderData() (Hook para Pegar Dados)**

Este hook pega os dados que o loader retornou:

```tsx
export function DashboardPage() {
  // Pega os dados carregados pelo loader
  const { message } = useLoaderData();
  
  return <div>{message}</div>;
}
```

---

### 6️⃣ **Link vs useNavigate**

#### **Link** - Para navegação declarativa (botões/links na tela)

```tsx
import { Link } from 'react-router-dom';

// Botão de navegação
<Link to="/incidents">Ver Incidents</Link>

// Link com estilos
<Link to="/login" className="btn btn-primary">
  Fazer Login
</Link>
```

#### **useNavigate** - Para navegação programática (no código)

```tsx
import { useNavigate } from 'react-router-dom';

export function LoginPage() {
  const navigate = useNavigate();
  
  const handleLogin = async () => {
    // Fazer login...
    await login(email, password);
    
    // Depois navegar para dashboard
    navigate('/dashboard');
  };
  
  return <button onClick={handleLogin}>Entrar</button>;
}
```

---

### 7️⃣ **useParams() (Pegar Parâmetros da URL)**

Para pegar parâmetros dinâmicos da URL:

```tsx
// URL: /incidents/123

import { useParams } from 'react-router-dom';

export function IncidentDetailPage() {
  const { id } = useParams(); // id = "123"
  
  return <div>Mostrando incident {id}</div>;
}
```

---

## 🎬 Exemplo Completo de Navegação

### **Cenário:** Usuário quer ver detalhes de um incident

```tsx
// 1. Na lista de incidents, tem um link:
<Link to="/incidents/123">Ver detalhes</Link>

// 2. Usuário clica no link

// 3. React Router chama o loader:
loader: async ({ params }) => {
  const incident = await fetchIncident(params.id); // params.id = "123"
  return { incident };
}

// 4. Componente é renderizado com os dados:
export function IncidentDetailPage() {
  const { id } = useParams();           // id = "123"
  const { incident } = useLoaderData(); // incident = dados da API
  
  return (
    <div>
      <h1>{incident.title}</h1>
      <p>{incident.description}</p>
    </div>
  );
}
```

---

## 📁 Estrutura de Arquivos

```
src/
├── router/
│   └── index.tsx              # ← Configuração de todas as rotas
├── layouts/
│   └── Layout.tsx             # ← Layout compartilhado (header/footer)
├── pages/
│   ├── login/
│   │   └── LoginPage.tsx      # ← Página de login
│   ├── dashboard/
│   │   └── DashboardPage.tsx  # ← Página do dashboard
│   └── incident/
│       ├── IncidentListPage.tsx    # ← Lista de incidents
│       └── IncidentDetailPage.tsx  # ← Detalhes de um incident
└── main.tsx                   # ← Entry point (usa o router)
```

---

## 🔄 Fluxo Completo de uma Navegação

```
┌─────────────────────────────────────────────────────┐
│ 1. Usuário clica em "Ver Incident 1"               │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 2. React Router identifica a rota: /incidents/:id  │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 3. Chama o loader da rota                          │
│    loader: async ({ params }) => { ... }           │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 4. Loader busca dados da API                       │
│    const incident = await fetchIncident(params.id) │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 5. Dados retornam do loader                        │
│    return { incident }                             │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 6. React Router renderiza o componente             │
│    <IncidentDetailPage />                          │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 7. Componente usa useLoaderData()                  │
│    const { incident } = useLoaderData()            │
└────────────────┬────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────┐
│ 8. Dados são exibidos na tela                      │
│    <h1>{incident.title}</h1>                       │
└─────────────────────────────────────────────────────┘
```

---

## 🎨 Vantagens do React Router

✅ **Navegação rápida** - Não recarrega a página  
✅ **URLs amigáveis** - URLs limpas e compartilháveis  
✅ **Data loading** - Carrega dados antes de renderizar  
✅ **Error handling** - Tratamento de erros por rota  
✅ **Rotas aninhadas** - Estrutura hierárquica  
✅ **Type-safe** - Suporte completo ao TypeScript  

---

## 🚀 Próximos Passos

1. **Rotas protegidas** - Autenticação
2. **Lazy loading** - Carregar rotas sob demanda
3. **Search params** - Parâmetros de query (?page=1)
4. **Nested routes** - Rotas dentro de rotas
5. **Transitions** - Animações entre rotas

---

## 📚 Recursos

- [Documentação Oficial](https://reactrouter.com/)
- [Tutorial Interativo](https://reactrouter.com/en/main/start/tutorial)
- [Exemplos](https://github.com/remix-run/react-router/tree/main/examples)

---

## ❓ Perguntas Frequentes

**P: Posso ter múltiplos layouts?**  
R: Sim! Cada rota pode ter seu próprio layout.

**P: Como faço redirect?**  
R: Use `redirect` nas rotas ou `navigate('/path')` no código.

**P: Posso passar props para as rotas?**  
R: Não diretamente. Use loaders ou context.

**P: Como faço rotas protegidas?**  
R: Use um loader que verifica autenticação e retorna erro se não autenticado.

