# 🎨 Guia de Uso do blip-ds (Design System da Blip)

## 📦 O que é o blip-ds?

O **blip-ds** é o Design System oficial da Blip, que fornece componentes, cores, tipografia e padrões de design consistentes para aplicações Blip.

**Documentação:** [https://design.blip.ai/](https://design.blip.ai/)

## 📋 Índice

1. [Como Usar no Projeto](#-como-usar-no-projeto)
2. [Sistema de Cores](#-sistema-de-cores)
3. [Tipografia](#-tipografia)
4. [Componentes React](#-componentes-react)
5. [Ícones](#-ícones)
6. [Web Components](#-web-components)
7. [Boas Práticas](#-boas-práticas)

---

## 🚀 Como Usar no Projeto

### 1️⃣ **Importar Variáveis SCSS**

```scss
// Em qualquer arquivo .scss
@import "~blip-ds/dist/collection/styles/_colors.scss";
@import "~blip-ds/dist/collection/styles/_fonts.scss";
```

### 2️⃣ **Usar Variáveis de Cores**

```scss
.meu-componente {
  background-color: $color-primary-500;
  color: $color-neutral-100;
  border: 1px solid $color-neutral-700;
}
```

---

## 🎨 Sistema de Cores

### **Cores Primárias**

```scss
$color-primary-50   // Muito claro
$color-primary-100
$color-primary-200
$color-primary-300
$color-primary-400
$color-primary-500  // ← Cor principal (mais usada)
$color-primary-600
$color-primary-700
$color-primary-800
$color-primary-900  // Muito escuro
```

**Exemplo de uso:**
```scss
.btn-primary {
  background-color: $color-primary-500;
  color: white;
  
  &:hover {
    background-color: $color-primary-600;
  }
}
```

---

### **Cores Neutras** (Para backgrounds, textos, bordas)

```scss
$color-neutral-50   // Branco
$color-neutral-100  // Texto principal
$color-neutral-200
$color-neutral-300  // Texto secundário
$color-neutral-400  // Texto desabilitado
$color-neutral-500
$color-neutral-600
$color-neutral-700  // Bordas
$color-neutral-800  // Background de cards
$color-neutral-900  // Background escuro
```

**Exemplo de uso:**
```scss
.card {
  background-color: $color-neutral-800;
  border: 1px solid $color-neutral-700;
  color: $color-neutral-100;
}

.text-secondary {
  color: $color-neutral-400;
}
```

---

### **Cores de Status**

```scss
// Sucesso (verde)
$color-success-500

// Erro (vermelho)
$color-error-500

// Aviso (amarelo)
$color-warning-500

// Info (azul)
$color-info-500
```

**Exemplo de uso:**
```scss
.badge-success {
  background-color: rgba(34, 197, 94, 0.2);
  color: $color-success-500;
}

.badge-error {
  background-color: rgba(239, 68, 68, 0.2);
  color: $color-error-500;
}
```

---

## 📝 Tipografia

### **Font Family**

```scss
$font-family-base  // Fonte padrão do sistema
```

**Exemplo:**
```scss
body {
  font-family: $font-family-base;
}
```

---

## 🎯 Padrões de Design

### **Backgrounds**

```scss
// Background principal da página
.page-background {
  background-color: $color-neutral-100;
}

// Background de cards
.card-background {
  background-color: $color-neutral-800;
}

// Background escuro (header, footer)
.dark-background {
  background-color: $color-neutral-900;
}
```

---

### **Textos**

```scss
// Texto principal
.text-primary {
  color: $color-neutral-100;
}

// Texto secundário
.text-secondary {
  color: $color-neutral-400;
}

// Texto desabilitado
.text-disabled {
  color: $color-neutral-500;
}
```

---

### **Bordas**

```scss
.border {
  border: 1px solid $color-neutral-700;
}

.border-primary {
  border: 1px solid $color-primary-500;
}
```

---

### **Botões**

```scss
.btn-primary {
  background-color: $color-primary-500;
  color: white;
  border: none;
  padding: 0.75rem 1.5rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
  
  &:hover {
    background-color: $color-primary-600;
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.btn-secondary {
  background-color: transparent;
  color: $color-neutral-100;
  border: 1px solid $color-neutral-700;
  
  &:hover {
    border-color: $color-primary-500;
    color: $color-primary-500;
  }
}
```

---

### **Inputs**

```scss
.input {
  padding: 0.75rem;
  border: 1px solid $color-neutral-700;
  border-radius: 4px;
  background-color: $color-neutral-900;
  color: $color-neutral-100;
  font-size: 1rem;
  transition: border-color 0.2s;
  
  &:focus {
    outline: none;
    border-color: $color-primary-500;
  }
  
  &::placeholder {
    color: $color-neutral-500;
  }
}
```

---

### **Cards**

```scss
.card {
  background-color: $color-neutral-800;
  border: 1px solid $color-neutral-700;
  border-radius: 8px;
  padding: 1.5rem;
  transition: transform 0.2s, border-color 0.2s;
  
  &:hover {
    transform: translateY(-2px);
    border-color: $color-primary-500;
  }
}
```

---

### **Badges**

```scss
.badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.875rem;
  font-weight: 500;
  text-transform: capitalize;
  
  &--success {
    background-color: rgba(34, 197, 94, 0.2);
    color: $color-success-500;
  }
  
  &--error {
    background-color: rgba(239, 68, 68, 0.2);
    color: $color-error-500;
  }
  
  &--warning {
    background-color: rgba(251, 191, 36, 0.2);
    color: $color-warning-500;
  }
}
```

---

## 📐 Espaçamento

```scss
// Use múltiplos de 0.5rem (8px)
padding: 0.5rem;   // 8px
padding: 0.75rem;  // 12px
padding: 1rem;     // 16px
padding: 1.5rem;   // 24px
padding: 2rem;     // 32px
```

---

## 🎨 Exemplo Completo de Componente

```scss
@import "~blip-ds/dist/collection/styles/_colors.scss";

.incident-card {
  // Background e borda
  background-color: $color-neutral-800;
  border: 1px solid $color-neutral-700;
  border-radius: 8px;
  padding: 1.5rem;
  
  // Transições
  transition: transform 0.2s, border-color 0.2s;
  
  &:hover {
    transform: translateY(-2px);
    border-color: $color-primary-500;
  }
  
  &__title {
    color: $color-neutral-100;
    font-size: 1.5rem;
    margin-bottom: 0.5rem;
  }
  
  &__description {
    color: $color-neutral-400;
    line-height: 1.6;
  }
  
  &__status {
    display: inline-block;
    padding: 0.25rem 0.75rem;
    border-radius: 12px;
    font-size: 0.875rem;
    font-weight: 500;
    
    &--open {
      background-color: rgba(239, 68, 68, 0.2);
      color: #ef4444;
    }
    
    &--resolved {
      background-color: rgba(34, 197, 94, 0.2);
      color: #22c55e;
    }
  }
  
  &__button {
    margin-top: 1rem;
    padding: 0.75rem 1.5rem;
    background-color: $color-primary-500;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    
    &:hover {
      background-color: $color-primary-600;
    }
  }
}
```

---

## 🎯 Ícones

O Blip DS possui **576 ícones** disponíveis! 🎉

### **Como Usar Ícones**

#### **1. Importar o componente BdsIcon**

```tsx
import { BdsIcon } from "blip-ds/dist/blip-ds-react";

// Ou importar diretamente do web component
import "blip-ds/dist/collection/components/icon/icon.css";
```

#### **2. Usar em React/TypeScript**

```tsx
// Ícone básico
<BdsIcon name="dashboard" size="small"></BdsIcon>

// Com cor
<BdsIcon name="bell" size="medium" color="primary"></BdsIcon>

// Com tema (outline ou solid)
<BdsIcon name="heart" size="large" theme="solid"></BdsIcon>
```

#### **3. Props Disponíveis**

| Prop | Tipo | Padrão | Descrição |
|------|------|--------|-----------|
| `name` | `string` | - | **Obrigatório.** Nome do ícone |
| `size` | `"small" \| "medium" \| "large"` | `"medium"` | Tamanho do ícone |
| `color` | `string` | - | Cor do ícone (ex: `"primary"`, `"#FF0000"`) |
| `theme` | `"outline" \| "solid"` | `"outline"` | Estilo do ícone |
| `ariaLabel` | `string` | - | Label para acessibilidade |

#### **4. Lista Completa de Ícones (576 ícones)**

<details>
<summary><b>📋 Clique para ver todos os ícones disponíveis</b></summary>

```json
[
  "123", "ab", "add", "agent", "agent-bot", "ai", "ai-image",
  "air-balloon", "airplane", "align-center", "align-left", "align-right",
  "appearance", "array", "arrow-ball-down", "arrow-ball-left",
  "arrow-ball-right", "arrow-ball-up", "arrow-down", "arrow-filter-table",
  "arrow-first", "arrow-last", "arrow-left", "arrow-right", "arrow-up",
  "attach", "attention", "audio", "audio-closed", "automation",
  "avatar-bot", "avatar-user", "backspace", "bag", "barcode", "bell",
  "bill", "blip-ai", "blip-chat", "blip-forum", "blip-ideas",
  "blip-tutorials", "book", "bot-text", "bottom-sheet", "brain-ai",
  "bug-report", "builder-carrousel", "builder-debug", "builder-guardrails",
  "builder-http", "builder-java-script", "builder-mcp", "builder-menu",
  "builder-new-state", "builder-openapi", "builder-publish-bot",
  "builder-quick-reply", "builder-redirect", "builder-router",
  "builder-test-bot", "builder-text-message", "builder-tracking",
  "builder-variable", "builder-variable-context", "business", "button",
  "calendar", "camera", "cart-shop", "catalog", "channels", "chart-bar",
  "chart-column", "chart-line", "chart-pizza", "check", "checkball",
  "checkbox", "chip", "clipboard", "clock", "close", "cloud", "cloud-2",
  "code", "command", "company", "conections", "contact", "cookie", "copy",
  "custom-channel", "data-security", "date-time", "debug", "delete",
  "deslike", "dolar", "double-check", "download", "duplicate",
  "dynamic-content", "edit", "email", "emoji", "emoji-negative",
  "emoji-neutral", "error", "euro", "exit", "expand-fill", "expand-full",
  "external-file", "eye-closed", "eye-open", "facebook", "false", "faq",
  "favorite", "file-csv", "file-doc", "file-empty-file", "file-gif",
  "file-image", "file-image-broken", "file-image-expired",
  "file-java-script", "file-json", "file-name-csv", "file-name-doc",
  "file-name-pdf", "file-name-ppt", "file-name-txt", "file-name-xls",
  "file-name-zip", "file-new", "file-notes", "file-pdf", "file-ppt",
  "file-txt", "file-txt-1", "file-video-expired", "filter", "filter-table",
  "folder", "folder-save", "gift", "guide", "h-1", "h-2", "h-3", "h-4",
  "h-5", "h-6", "heart", "home", "http", "info", "instagram",
  "integration", "integrations-channels", "javascript", "keyboard", "less",
  "level-up", "library", "like", "link", "list", "loading", "localization",
  "localization-ask", "localization-send", "lock", "logout", "mail",
  "mark", "megaphone", "menu-dot", "menu-hamburger", "message-active",
  "message-ballon", "message-error", "message-read", "message-received",
  "message-sent", "message-talk", "message-total", "message-unread",
  "messenger", "monitoring", "more-options-horizontal",
  "more-options-vertical", "mouse", "move", "nato-flag", "notebook",
  "notes", "object", "openfinance", "order-elements", "ordered-list",
  "ordering-aleatory", "ordering-ascending", "ordering-descending",
  "organize-blocks", "organize-list", "paint", "paperplane", "paste",
  "pause", "payment-card", "payment-card-cvc", "phone-keyboard",
  "piggy-bank", "pin", "pix", "play", "plugin", "plus", "primeiro-acesso",
  "priorization", "qrcode", "question", "quote", "radiobutton", "real",
  "redirect", "redo", "refresh", "refresh-all", "reply", "resources",
  "restore", "robot", "robot-2", "robot-3", "robot-4", "robot-5", "sale",
  "save", "save-disk", "save-flag", "scissor", "screen-fill", "screen-full",
  "search", "send", "service-queue", "settings-adjusments",
  "settings-builder", "settings-general", "share", "side-menu", "site",
  "skills", "smartphone", "sms", "sparkle-ai", "speaker", "speaker-ai",
  "sso", "status", "store", "tag", "target", "team", "telegram", "text-ai",
  "text-style-bold", "text-style-italic", "text-style-strikethrough",
  "text-style-underline", "text-variable", "ticket", "time-passed",
  "toggle", "tracking", "transfer", "trash", "trophy", "true", "typing",
  "undo", "unlock", "unordered-list", "unpin", "unstyled", "upload",
  "user-active", "user-default", "user-engaged", "user-favorite",
  "variable", "verified", "video", "video-broken", "video-calling",
  "video-closed", "video-ended", "voip", "voip-call", "voip-calling",
  "voip-ended", "voip-finish", "voip-new", "voip-receiving", "wallet",
  "warning", "whatsapp", "xml"
]
```

**Nota:** Há também ícones de bandeiras de países (ex: `brazil-flag`, `usa-flag`, etc.)

</details>

#### **5. Exemplos de Uso**

```tsx
// Navegação
<BdsIcon name="dashboard" size="small"></BdsIcon>
<BdsIcon name="list" size="small"></BdsIcon>
<BdsIcon name="home" size="small"></BdsIcon>

// Ações
<BdsIcon name="add" size="medium"></BdsIcon>
<BdsIcon name="edit" size="medium"></BdsIcon>
<BdsIcon name="delete" size="medium"></BdsIcon>
<BdsIcon name="save" size="medium"></BdsIcon>

// Status
<BdsIcon name="check" size="small" color="success"></BdsIcon>
<BdsIcon name="close" size="small" color="error"></BdsIcon>
<BdsIcon name="warning" size="small" color="warning"></BdsIcon>
<BdsIcon name="info" size="small" color="primary"></BdsIcon>

// Comunicação
<BdsIcon name="message-sent" size="medium"></BdsIcon>
<BdsIcon name="message-received" size="medium"></BdsIcon>
<BdsIcon name="message-unread" size="medium"></BdsIcon>
<BdsIcon name="bell" size="medium"></BdsIcon>

// Mídia
<BdsIcon name="camera" size="medium"></BdsIcon>
<BdsIcon name="video" size="medium"></BdsIcon>
<BdsIcon name="audio" size="medium"></BdsIcon>
<BdsIcon name="file-image" size="medium"></BdsIcon>

// Usuário
<BdsIcon name="avatar-user" size="large"></BdsIcon>
<BdsIcon name="user-active" size="medium"></BdsIcon>
<BdsIcon name="user-engaged" size="medium"></BdsIcon>
<BdsIcon name="logout" size="medium"></BdsIcon>

// Setas
<BdsIcon name="arrow-left" size="small"></BdsIcon>
<BdsIcon name="arrow-right" size="small"></BdsIcon>
<BdsIcon name="arrow-up" size="small"></BdsIcon>
<BdsIcon name="arrow-down" size="small"></BdsIcon>

// Utilitários
<BdsIcon name="search" size="medium"></BdsIcon>
<BdsIcon name="filter" size="medium"></BdsIcon>
<BdsIcon name="settings-general" size="medium"></BdsIcon>
<BdsIcon name="more-options-vertical" size="medium"></BdsIcon>
```

#### **6. Como Descobrir Ícones Disponíveis**

```bash
# Listar todos os ícones
cat node_modules/blip-tokens/build/json/assets_icons.json | jq 'keys'

# Contar total de ícones
cat node_modules/blip-tokens/build/json/assets_icons.json | jq 'keys | length'
# Resultado: 660 (incluindo outline e solid)
```

#### **7. Dicas de Uso**

✅ **Use ícones consistentemente** - Escolha ícones que façam sentido no contexto
✅ **Combine com texto** - Ícones sozinhos podem ser ambíguos
✅ **Use tamanhos apropriados** - `small` para navegação, `medium` para ações, `large` para destaque
✅ **Considere acessibilidade** - Use `ariaLabel` para ícones decorativos
✅ **Teste em diferentes temas** - Alguns ícones ficam melhores em `outline` ou `solid`

---

## 🔍 Como Descobrir Cores Disponíveis

### **Método 1: Explorar o arquivo de cores**

```bash
cat node_modules/blip-ds/dist/collection/styles/_colors.scss
```

### **Método 2: Usar no código e ver no DevTools**

```scss
.meu-componente {
  background-color: $color-primary-500;
}
```

Depois inspecione no navegador para ver o valor real.

---

## 📚 Arquivos Disponíveis no blip-ds

```
node_modules/blip-ds/dist/collection/styles/
├── _colors.scss      # ← Variáveis de cores
├── _fonts.scss       # ← Variáveis de tipografia
├── _resets.scss      # ← Reset CSS
├── _media.scss       # ← Media queries
├── _mixins.scss      # ← Mixins úteis
├── _zindex.scss      # ← Z-index padrões
└── theme/
    ├── theme-dark.scss
    └── theme-light.scss
```

---

## ⚡ Dicas

1. **Sempre use variáveis** - Nunca hardcode cores
2. **Mantenha consistência** - Use as mesmas cores para os mesmos propósitos
3. **Teste em dark mode** - As cores são otimizadas para ambos os modos
4. **Use transições** - Adicione transições suaves para melhor UX
5. **Siga o padrão** - Use os padrões de espaçamento e tamanhos

---

## 🎯 Checklist de Design

- [ ] Usar cores do blip-ds
- [ ] Seguir padrão de espaçamento (múltiplos de 0.5rem)
- [ ] Adicionar transições em interações
- [ ] Usar border-radius consistente (4px, 8px, 12px)
- [ ] Testar em diferentes tamanhos de tela
- [ ] Manter contraste adequado para acessibilidade

---

## 📖 Referências

- [Documentação do blip-ds](https://design.blip.ai/)
- [Design Tokens](https://design.blip.ai/design-tokens)
- [Componentes](https://design.blip.ai/components)

