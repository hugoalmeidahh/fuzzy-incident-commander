# 🚀 Incident Commander - React Router + blip-ds

## ✅ O que foi implementado

### 1. **React Router v6** com recursos modernos
- ✅ Rotas configuradas
- ✅ Layout compartilhado
- ✅ Data loading com loaders
- ✅ Error boundaries
- ✅ Navegação programática e declarativa

### 2. **blip-ds** (Design System da Blip)
- ✅ Variáveis de cores importadas
- ✅ Estilos consistentes
- ✅ Padrões de design seguidos

### 3. **Estrutura de Páginas**
- ✅ Dashboard (`/`)
- ✅ Login (`/login`)
- ✅ Lista de Incidents (`/incidents`)
- ✅ Detalhes de Incident (`/incidents/:id`)
- ✅ Página de Erro

---

## 📁 Estrutura do Projeto

```
frontend/
├── src/
│   ├── router/
│   │   └── index.tsx              # Configuração das rotas
│   ├── layouts/
│   │   ├── Layout.tsx             # Layout principal
│   │   └── Layout.scss            # Estilos do layout
│   ├── pages/
│   │   ├── login/
│   │   │   ├── LoginPage.tsx
│   │   │   └── LoginPage.scss
│   │   ├── dashboard/
│   │   │   ├── DashboardPage.tsx
│   │   │   └── DashboardPage.scss
│   │   ├── incident/
│   │   │   ├── IncidentListPage.tsx
│   │   │   ├── IncidentListPage.scss
│   │   │   ├── IncidentDetailPage.tsx
│   │   │   └── IncidentDetailPage.scss
│   │   └── error/
│   │       ├── ErrorPage.tsx
│   │       └── ErrorPage.scss
│   ├── index.scss                 # Reset CSS + blip-ds
│   ├── main.tsx                   # Entry point
│   └── App.tsx                    # (não usado mais)
├── REACT_ROUTER_GUIA.md          # Guia completo do React Router
├── BLIP_DS_GUIA.md               # Guia de uso do blip-ds
└── ROUTER_GUIDE.md               # Guia técnico do router
```

---

## 🎯 Como Funciona o React Router

### **Fluxo de Navegação:**

```
1. Usuário clica em um link
   ↓
2. React Router identifica a rota
   ↓
3. Chama o loader (se existir)
   ↓
4. Loader busca dados da API
   ↓
5. Componente é renderizado com os dados
   ↓
6. useLoaderData() pega os dados
   ↓
7. Dados são exibidos na tela
```

### **Componentes Principais:**

- **`<Outlet />`** - Onde as páginas filhas aparecem
- **`useLoaderData()`** - Pega dados do loader
- **`useNavigate()`** - Navegação programática
- **`useParams()`** - Pega parâmetros da URL
- **`<Link>`** - Navegação declarativa

---

## 🎨 Sistema de Cores (blip-ds)

### **Cores Principais:**

```scss
$color-primary-500    // Cor principal (botões, links)
$color-neutral-800    // Background de cards
$color-neutral-700    // Bordas
$color-neutral-100    // Texto principal
$color-neutral-400    // Texto secundário
```

### **Cores de Status:**

```scss
$color-success-500    // Verde (sucesso)
$color-error-500      // Vermelho (erro)
$color-warning-500    // Amarelo (aviso)
$color-info-500       // Azul (info)
```

---

## 🚀 Como Rodar

```bash
# Instalar dependências
npm install

# Rodar em desenvolvimento
npm run dev

# Build para produção
npm run build

# Preview do build
npm run preview
```

**Acesse:** http://localhost:5174/

---

## 📚 Rotas Disponíveis

| Rota | Descrição | Componente |
|------|-----------|------------|
| `/` | Dashboard principal | `DashboardPage` |
| `/login` | Página de login | `LoginPage` |
| `/incidents` | Lista de incidents | `IncidentListPage` |
| `/incidents/:id` | Detalhes do incident | `IncidentDetailPage` |
| `*` | Página de erro | `ErrorPage` |

---

## 🎓 Conceitos Importantes

### **1. Rotas**
São os "endereços" da aplicação:
```tsx
path: "/incidents/:id"  // :id é um parâmetro dinâmico
```

### **2. Loaders**
Carregam dados antes de mostrar a página:
```tsx
loader: async ({ params }) => {
  const data = await fetchData(params.id);
  return { data };
}
```

### **3. Layout**
Estrutura compartilhada (header, footer):
```tsx
<Layout>
  <Outlet /> {/* Páginas aparecem aqui */}
</Layout>
```

### **4. Navegação**
```tsx
// Declarativa (botões/links)
<Link to="/incidents">Ver Incidents</Link>

// Programática (no código)
const navigate = useNavigate();
navigate('/dashboard');
```

---

## 📖 Guias de Referência

1. **`REACT_ROUTER_GUIA.md`** - Guia visual e didático do React Router
2. **`BLIP_DS_GUIA.md`** - Guia completo de uso do blip-ds
3. **`ROUTER_GUIDE.md`** - Guia técnico e avançado

---

## 🔄 Próximos Passos

- [ ] Conectar com API real
- [ ] Implementar autenticação
- [ ] Adicionar rotas protegidas
- [ ] Implementar React Query para cache
- [ ] Adicionar loading states
- [ ] Implementar testes

---

## 💡 Dicas

1. **Sempre use variáveis do blip-ds** para cores
2. **Siga o padrão de nomenclatura** BEM para CSS
3. **Use loaders** para carregar dados
4. **Trate erros** com error boundaries
5. **Mantenha consistência** no design

---

## 🐛 Troubleshooting

**Problema:** Cores não aparecem  
**Solução:** Verifique se importou `_colors.scss` no arquivo

**Problema:** Rota não funciona  
**Solução:** Verifique se a rota está configurada em `router/index.tsx`

**Problema:** Dados não carregam  
**Solução:** Verifique se o loader está retornando os dados corretamente

---

## 📞 Suporte

- Documentação React Router: https://reactrouter.com/
- Design System Blip: https://design.blip.ai/
- Stack Overflow: https://stackoverflow.com/questions/tagged/react-router

---

**Desenvolvido com ❤️ usando React Router + blip-ds**

