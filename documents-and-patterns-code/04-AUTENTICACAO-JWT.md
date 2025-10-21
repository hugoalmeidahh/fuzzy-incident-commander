# Autenticação JWT - – Incident Commander

## Descrição
A camada de Autenticação e Segurança é um dos pilares fundamentais da aplicação. Seu objetivo é garantir que cada requisição seja devidamente autenticada e validada, protegendo tanto as APIs internas quanto as aplicações acessíveis por usuários finais.

## Tipos de Autenticação

O sistema utiliza dois tipos de autenticação, de acordo com o contexto da aplicação:

| Tipo        | Contexto de uso                                    | Camada           | Biblioteca principal |
|-------------|----------------------------------------------------|------------------|----------------------|
| Basic Auth  | APIs internas (comunicação entre serviços)         | Backend interno  | net/http BasicAuth   |
| Bearer JWT  | APIs BFFs (consumidas por aplicações frontend)     | Backend externo  | jwt-go, crypto/aes   |

## Basic Auth

O Basic Auth é utilizado exclusivamente em endpoints internos, ou seja, que só podem ser consumidos por outros serviços internos da infraestrutura.

### Exemplo de Requisição

```
Authorization: Basic <base64(USERNAME:PASSWORD)>
```

### Exemplo de Middleware

```go
package middleware

import (
    "encoding/base64"
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
)

// BasicAuthMiddleware valida credenciais Basic Auth
func BasicAuthMiddleware(username, password string) gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Credenciais não fornecidas",
            })
            c.Abort()
            return
        }
        
        // Remove "Basic " prefix
        if !strings.HasPrefix(auth, "Basic ") {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Formato de autenticação inválido",
            })
            c.Abort()
            return
        }
        
        // Decode base64
        encoded := strings.TrimPrefix(auth, "Basic ")
        decoded, err := base64.StdEncoding.DecodeString(encoded)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Credenciais inválidas",
            })
            c.Abort()
            return
        }
        
        // Split username:password
        credentials := strings.SplitN(string(decoded), ":", 2)
        if len(credentials) != 2 {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Credenciais inválidas",
            })
            c.Abort()
            return
        }
        
        // Validate
        if credentials[0] != username || credentials[1] != password {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Credenciais inválidas",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

### Uso no Router

```go
// Rotas internas com Basic Auth
internal := r.Group("/internal")
internal.Use(middleware.BasicAuthMiddleware(
    config.GetString("BASIC_AUTH_USER"),
    config.GetString("BASIC_AUTH_PASSWORD"),
))
{
    internal.POST("/events", internalHandler.HandleEvent)
}
```

## Bearer JWT

O JWT (JSON Web Token) é utilizado para autenticação de usuários finais, garantindo segurança, isolamento de contexto e sigilo de informações sensíveis.

### Regras de Segurança para o JWT

1. **Somente dados de identificação e permissão** devem ser incluídos no payload
2. **Evite armazenar dados abertos** de usuário (como nome, email, etc)
3. **Caso sejam necessários**, devem ser criptografados antes de compor o token
4. **Fingerprint do dispositivo** deve estar presente em alguns contextos
5. **O payload deve ser criptografado** com AES-256-CBC
6. **Nunca exponha tokens** em logs, URLs ou variáveis públicas

### Estrutura do Payload do JWT

#### Payload Raiz (antes da criptografia)

```json
{
  "sub": "N2YyNTRjMjZlYzYzMWYyZmU0OWZjOGUyN2...",
  "iat": 1759762231,
  "exp": 1759848631
}
```

Onde `sub` é o payload criptografado com AES-256-CBC.

#### Payload Descriptografado (conteúdo de `sub`)

```go
type AuthTokenPayload struct {
    Sub          *int64  `json:"sub,omitempty"`
    Email        string  `json:"email"`
    Name         *string `json:"name,omitempty"`
    Referrer     *string `json:"referrer,omitempty"`
    FingerprintHash string `json:"fingerprint_hash"`
}
```

### Implementação

#### 1. Estruturas e Constantes

```go
package auth

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "encoding/json"
    "errors"
    "io"
    "time"
    
    "github.com/golang-jwt/jwt/v5"
)

const (
    JWTExpirationTime = 24 * time.Hour
    AESKeySize        = 32 // 256 bits
)

type AuthTokenPayload struct {
    Sub             *int64  `json:"sub,omitempty"`
    Email           string  `json:"email"`
    Name            *string `json:"name,omitempty"`
    Referrer        *string `json:"referrer,omitempty"`
    FingerprintHash string  `json:"fingerprint_hash"`
}

type JWTClaims struct {
    Sub string `json:"sub"` // Criptografado com AES-256-CBC
    jwt.RegisteredClaims
}

type AuthService struct {
    jwtSecret    []byte
    aesKey       []byte
    tokenRepo    TokenRepository
}

func NewAuthService(jwtSecret, aesKey []byte, tokenRepo TokenRepository) *AuthService {
    return &AuthService{
        jwtSecret: jwtSecret,
        aesKey:    aesKey,
        tokenRepo: tokenRepo,
    }
}
```

#### 2. Geração de Token JWT

```go
// GenerateToken gera um token JWT com payload criptografado
func (s *AuthService) GenerateToken(payload AuthTokenPayload) (string, error) {
    // Serializa o payload
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return "", errors.New("erro ao serializar payload")
    }
    
    // Criptografa o payload com AES-256-CBC
    encryptedSub, err := s.encryptAES(payloadJSON)
    if err != nil {
        return "", errors.New("erro ao criptografar payload")
    }
    
    // Cria os claims do JWT
    claims := &JWTClaims{
        Sub: encryptedSub,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(JWTExpirationTime)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
        },
    }
    
    // Gera o token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString(s.jwtSecret)
    if err != nil {
        return "", errors.New("erro ao assinar token")
    }
    
    return tokenString, nil
}
```

#### 3. Validação e Descriptografia de Token

```go
// ValidateToken valida e descriptografa um token JWT
func (s *AuthService) ValidateToken(tokenString string) (*AuthTokenPayload, error) {
    // Parse do token
    token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("método de assinatura inválido")
        }
        return s.jwtSecret, nil
    })
    
    if err != nil {
        return nil, errors.New("token inválido")
    }
    
    // Valida os claims
    claims, ok := token.Claims.(*JWTClaims)
    if !ok || !token.Valid {
        return nil, errors.New("token inválido")
    }
    
    // Descriptografa o payload
    decryptedPayload, err := s.decryptAES(claims.Sub)
    if err != nil {
        return nil, errors.New("erro ao descriptografar payload")
    }
    
    // Deserializa o payload
    var authPayload AuthTokenPayload
    if err := json.Unmarshal(decryptedPayload, &authPayload); err != nil {
        return nil, errors.New("erro ao deserializar payload")
    }
    
    return &authPayload, nil
}
```

#### 4. Criptografia AES-256-CBC

```go
// encryptAES criptografa dados com AES-256-CBC
func (s *AuthService) encryptAES(plaintext []byte) (string, error) {
    block, err := aes.NewCipher(s.aesKey)
    if err != nil {
        return "", err
    }
    
    // Gera IV aleatório
    iv := make([]byte, aes.BlockSize)
    if _, err := io.ReadFull(rand.Reader, iv); err != nil {
        return "", err
    }
    
    // Padding PKCS7
    plaintext = s.pkcs7Padding(plaintext, aes.BlockSize)
    
    // Criptografa
    ciphertext := make([]byte, len(plaintext))
    mode := cipher.NewCBCEncrypter(block, iv)
    mode.CryptBlocks(ciphertext, plaintext)
    
    // Combina IV + ciphertext
    encrypted := append(iv, ciphertext...)
    
    // Encode base64
    return base64.StdEncoding.EncodeToString(encrypted), nil
}

// decryptAES descriptografa dados com AES-256-CBC
func (s *AuthService) decryptAES(ciphertext string) ([]byte, error) {
    // Decode base64
    encrypted, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return nil, err
    }
    
    block, err := aes.NewCipher(s.aesKey)
    if err != nil {
        return nil, err
    }
    
    // Extrai IV
    if len(encrypted) < aes.BlockSize {
        return nil, errors.New("ciphertext muito curto")
    }
    
    iv := encrypted[:aes.BlockSize]
    ciphertextBytes := encrypted[aes.BlockSize:]
    
    // Descriptografa
    mode := cipher.NewCBCDecrypter(block, iv)
    plaintext := make([]byte, len(ciphertextBytes))
    mode.CryptBlocks(plaintext, ciphertextBytes)
    
    // Remove padding
    plaintext = s.pkcs7UnPadding(plaintext)
    
    return plaintext, nil
}

// pkcs7Padding adiciona padding PKCS7
func (s *AuthService) pkcs7Padding(data []byte, blockSize int) []byte {
    padding := blockSize - len(data)%blockSize
    padtext := make([]byte, padding)
    for i := range padtext {
        padtext[i] = byte(padding)
    }
    return append(data, padtext...)
}

// pkcs7UnPadding remove padding PKCS7
func (s *AuthService) pkcs7UnPadding(data []byte) []byte {
    length := len(data)
    if length == 0 {
        return data
    }
    
    unpadding := int(data[length-1])
    if unpadding > length {
        return data
    }
    
    return data[:(length - unpadding)]
}
```

#### 5. Middleware de Autenticação JWT

```go
package middleware

import (
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
)

// JWTAuthMiddleware valida tokens JWT
func JWTAuthMiddleware(authService *auth.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extrai o token do header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Token não fornecido",
            })
            c.Abort()
            return
        }
        
        // Remove "Bearer " prefix
        if !strings.HasPrefix(authHeader, "Bearer ") {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Formato de token inválido",
            })
            c.Abort()
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        
        // Valida o token
        payload, err := authService.ValidateToken(tokenString)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "unauthorized",
                "message": "Token inválido ou expirado",
            })
            c.Abort()
            return
        }
        
        // Injeta o usuário autenticado no contexto
        c.Set("user", payload)
        
        c.Next()
    }
}
```

#### 6. Uso no Handler

```go
// Login autentica um usuário e retorna um token JWT
func (h *AuthHandler) Login(c *gin.Context) {
    var input LoginInput
    
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid_request",
            "message": "Dados inválidos",
        })
        return
    }
    
    // Valida credenciais
    account, err := h.accountService.GetByEmail(c.Request.Context(), input.Email)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "unauthorized",
            "message": "Credenciais inválidas",
        })
        return
    }
    
    // Verifica senha
    if err := bcrypt.CompareHashAndPassword(
        []byte(account.PasswordHash),
        []byte(input.Password),
    ); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "unauthorized",
            "message": "Credenciais inválidas",
        })
        return
    }
    
    // Gera fingerprint (simplificado - implementar lógica completa)
    fingerprint := generateFingerprint(c)
    
    // Cria payload do token
    payload := auth.AuthTokenPayload{
        Sub:             &account.ID,
        Email:           account.Email,
        Name:            &account.Name,
        FingerprintHash: fingerprint,
    }
    
    // Gera token
    token, err := h.authService.GenerateToken(payload)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "internal_error",
            "message": "Erro ao gerar token",
        })
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "token": token,
        "type": "Bearer",
        "expires_in": 86400, // 24 horas em segundos
    })
}

// generateFingerprint gera um hash do fingerprint do dispositivo
func generateFingerprint(c *gin.Context) string {
    // Implementar lógica de fingerprint
    // Exemplo: combinar IP, User-Agent, etc
    return "fingerprint_hash_example"
}
```

#### 7. Uso no Router

```go
// Rotas públicas
public := r.Group("/api/v1")
{
    public.POST("/auth/login", authHandler.Login)
    public.POST("/auth/register", authHandler.Register)
}

// Rotas protegidas com JWT
protected := r.Group("/api/v1")
protected.Use(middleware.JWTAuthMiddleware(authService))
{
    protected.GET("/accounts/me", accountHandler.GetMe)
    protected.PUT("/accounts/me", accountHandler.UpdateMe)
}
```

## Boas Práticas

### 1. Segurança
- **Nunca exponha tokens** em logs
- **Use HTTPS** em produção
- **Valide expiração** do token
- **Implemente refresh tokens** para sessões longas

### 2. Fingerprint
- Combine múltiplos fatores (IP, User-Agent, etc)
- Hash o fingerprint antes de armazenar
- Valide o fingerprint em operações sensíveis

### 3. Criptografia
- Use AES-256-CBC com IV aleatório
- Nunca reutilize a mesma chave AES para múltiplos tokens
- Armazene as chaves de forma segura (vaults)

### 4. Performance
- Cache a validação de tokens quando possível
- Use Redis para blacklist de tokens revogados

### 5. Tratamento de Erros
- Não exponha detalhes de erros de criptografia
- Retorne mensagens genéricas para o cliente

## Exemplo de Configuração

```go
// config/config.go
package config

import (
    "os"
)

type Config struct {
    JWTSecret        string
    AESKey           string
    BasicAuthUser    string
    BasicAuthPass    string
}

func Load() (*Config, error) {
    return &Config{
        JWTSecret:     getEnv("JWT_SECRET", ""),
        AESKey:        getEnv("AES_KEY", ""),
        BasicAuthUser: getEnv("BASIC_AUTH_USER", ""),
        BasicAuthPass: getEnv("BASIC_AUTH_PASSWORD", ""),
    }, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

## Observações

1. **Vaults de Cloud**: As chaves devem ser carregadas de vaults seguros (AWS Secrets Manager, HashiCorp Vault, etc)
2. **Docker**: Use secrets do Docker ou variáveis de ambiente seguras
3. **Rotação de Chaves**: Implemente rotação periódica de chaves
4. **Logout**: Implemente blacklist de tokens para logout

