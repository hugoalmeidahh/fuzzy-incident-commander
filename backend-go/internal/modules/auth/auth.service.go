package auth

import (
	"context"

	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/account"
	"incident-commander/internal/modules/auth/dtos"
	userModule "incident-commander/internal/modules/user"
	userDtos "incident-commander/internal/modules/user/dtos"
	pkgCrypto "incident-commander/pkg/crypto"
	pkgErrors "incident-commander/pkg/errors"
	pkgJWT "incident-commander/pkg/jwt"
)

type AuthService interface {
	Login(ctx context.Context, input dtos.LoginInput) (*dtos.AuthOutput, error)
	Register(ctx context.Context, input dtos.RegisterInput) (*dtos.AuthOutput, error)
}

type authService struct {
	jwtService     *pkgJWT.JWTService
	userService    userModule.UserService
	accountService account.AccountService
}

func NewAuthService(jwtService *pkgJWT.JWTService, userService userModule.UserService, accountService account.AccountService) AuthService {
	return &authService{
		jwtService:     jwtService,
		userService:    userService,
		accountService: accountService,
	}
}

func (s *authService) Login(ctx context.Context, input dtos.LoginInput) (*dtos.AuthOutput, error) {
	user, err := s.userService.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return nil, pkgErrors.NewUnauthorizedError("credenciais inválidas")
	}

	if user == nil {
		return nil, pkgErrors.NewUnauthorizedError("credenciais inválidas")
	}

	if !user.IsActive {
		return nil, pkgErrors.NewUnauthorizedError("usuário inativo")
	}

	err = pkgCrypto.ComparePassword(user.PasswordHash, input.Password)
	if err != nil {
		return nil, pkgErrors.NewUnauthorizedError("credenciais inválidas")
	}

	_ = s.userService.UpdateLastLogin(ctx, user.ID)

	accounts, err := s.accountService.GetAccountsByUserID(ctx, user.ID, 1, 1)
	if err != nil || len(accounts.Accounts) == 0 {
		log.Warn().Int64("user_id", user.ID).Msg("user has no accounts")
		return nil, pkgErrors.NewInternalError("usuário sem conta associada")
	}

	account := accounts.Accounts[0]

	payload := pkgJWT.EncryptedPayload{
		UserID:          user.ID,
		Email:           user.Email,
		AccountID:       account.ID,
		FingerprintHash: generateFingerprint(ctx),
	}

	token, err := s.jwtService.GenerateToken(payload, account.Name)
	if err != nil {
		return nil, pkgErrors.NewInternalError("erro ao gerar token")
	}

	return &dtos.AuthOutput{
		Token:     token,
		Type:      "Bearer",
		ExpiresIn: 86400, // 24 horas em segundos
		User: &dtos.UserOutput{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
		},
	}, nil
}

func (s *authService) Register(ctx context.Context, input dtos.RegisterInput) (*dtos.AuthOutput, error) {
	createInput := userDtos.CreateUserInput{
		Email:    input.Email,
		Password: input.Password,
		Name:     input.Name,
	}

	userOutput, err := s.userService.CreateUser(ctx, createInput)
	if err != nil {
		return nil, err
	}

	accounts, err := s.accountService.GetAccountsByUserID(ctx, userOutput.ID, 1, 1)
	if err != nil || len(accounts.Accounts) == 0 {
		return nil, pkgErrors.NewInternalError("erro ao buscar conta criada")
	}

	account := accounts.Accounts[0]

	payload := pkgJWT.EncryptedPayload{
		UserID:          userOutput.ID,
		Email:           userOutput.Email,
		AccountID:       account.ID,
		FingerprintHash: generateFingerprint(ctx),
	}

	token, err := s.jwtService.GenerateToken(payload, account.Name)
	if err != nil {
		return nil, pkgErrors.NewInternalError("erro ao gerar token")
	}

	return &dtos.AuthOutput{
		Token:     token,
		Type:      "Bearer",
		ExpiresIn: 86400, // 24 horas em segundos
		User: &dtos.UserOutput{
			ID:    userOutput.ID,
			Email: userOutput.Email,
			Name:  userOutput.Name,
		},
	}, nil
}

func generateFingerprint(ctx context.Context) string {
	return "fingerprint_hash_example"
}
