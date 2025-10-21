# 🚀 Guia de Início Rápido - Incident Commander

## ⚡ Início Rápido (1 comando)

```bash
make up
```

**OU**

```bash
./start.sh
```

Isso irá:
1. ✅ Subir o PostgreSQL
2. ✅ Subir o Backend Go
3. ✅ Subir o Frontend React
4. ✅ Executar migrations
5. ✅ Popular o banco com dados de exemplo

## 📧 Credenciais de Acesso

Após a execução, você verá as credenciais no terminal:

### 👤 Administrador
- **Email**: `admin@incident.com`
- **Senha**: `admin123`

### 👤 Usuário Comum
- **Email**: `user@incident.com`
- **Senha**: `user123`

## 🌐 URLs de Acesso

- **Frontend**: http://localhost:3000
- **Backend**: http://localhost:8080
- **API Docs**: http://localhost:8080/swagger/index.html

## 📋 Comandos Mais Usados

```bash
# Ver todos os comandos
make help

# Ver logs
make logs

# Parar serviços
make down

# Reiniciar
make restart

# Executar seeds novamente
make seed
```

## 🐛 Problemas?

### Containers não iniciam
```bash
make clean
make up
```

### Ver logs de erro
```bash
make logs
```

### Limpar tudo e começar do zero
```bash
make clean
make up
```

---

**Pronto! Agora é só acessar http://localhost:3000 e fazer login! 🎉**

