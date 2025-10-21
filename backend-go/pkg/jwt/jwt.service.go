package jwt

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/pkg/crypto"
)

const (
	JWTExpirationTime = 24 * time.Hour
)

type EncryptedPayload struct {
	UserID          int64  `json:"user_id"`
	Email           string `json:"email"`
	AccountID       int64  `json:"account_id"`
	FingerprintHash string `json:"fingerprint_hash"`
}

type JWTClaims struct {
	Sub string `json:"sub"` // Payload criptografado com AES-256-CBC
	XUD string `json:"xud"` // Account name (custom claim)
	jwt.RegisteredClaims
}

type JWTService struct {
	jwtSecret []byte
	aesKey    []byte
}

func NewJWTService(jwtSecret, aesKey []byte) *JWTService {
	return &JWTService{
		jwtSecret: jwtSecret,
		aesKey:    aesKey,
	}
}

func (s *JWTService) GenerateToken(payload EncryptedPayload, accountName string) (string, error) {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal payload")
		return "", errors.New("erro ao serializar payload")
	}

	encryptedSub, err := crypto.EncryptAES(payloadJSON, s.aesKey)
	if err != nil {
		log.Error().Err(err).Msg("failed to encrypt payload")
		return "", errors.New("erro ao criptografar payload")
	}

	claims := &JWTClaims{
		Sub: encryptedSub,
		XUD: accountName, // Custom claim com nome da account
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(JWTExpirationTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		log.Error().Err(err).Msg("failed to sign token")
		return "", errors.New("erro ao assinar token")
	}

	return tokenString, nil
}

func (s *JWTService) ValidateToken(tokenString string) (*EncryptedPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inválido")
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		log.Error().Err(err).Msg("failed to parse token")
		return nil, errors.New("token inválido")
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token inválido")
	}

	decryptedPayload, err := crypto.DecryptAES(claims.Sub, s.aesKey)
	if err != nil {
		log.Error().Err(err).Msg("failed to decrypt payload")
		return nil, errors.New("erro ao descriptografar payload")
	}

	var encryptedPayload EncryptedPayload
	if err := json.Unmarshal(decryptedPayload, &encryptedPayload); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal payload")
		return nil, errors.New("erro ao deserializar payload")
	}

	return &encryptedPayload, nil
}

func (s *JWTService) ValidateTokenForMiddleware(tokenString string) (interface{}, error) {
	return s.ValidateToken(tokenString)
}
