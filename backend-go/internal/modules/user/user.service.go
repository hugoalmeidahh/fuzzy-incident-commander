package user

import (
	"context"
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"incident-commander/internal/modules/account"
	"incident-commander/internal/modules/user/dtos"
	"incident-commander/pkg/errors"

	"github.com/rs/zerolog/log"
)

type UserService interface {
	CreateUser(ctx context.Context, input dtos.CreateUserInput) (*dtos.UserOutput, error)
	GetUserByID(ctx context.Context, id int64) (*dtos.UserOutput, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetAllUsers(ctx context.Context, page, perPage int) (*dtos.PaginatedUsersOutput, error)
	UpdateUser(ctx context.Context, id int64, input dtos.UpdateUserInput) (*dtos.UserOutput, error)
	DeleteUser(ctx context.Context, id int64) error
	UpdateLastLogin(ctx context.Context, id int64) error
}

type userService struct {
	repo           UserRepository
	accountService account.AccountService
}

func NewUserService(repo UserRepository, accountService account.AccountService) UserService {
	return &userService{
		repo:           repo,
		accountService: accountService,
	}
}

func (s *userService) CreateUser(ctx context.Context, input dtos.CreateUserInput) (*dtos.UserOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	existing, err := s.repo.FindByEmail(ctx, input.Email)
	if err != nil {
		log.Error().Err(err).Str("email", input.Email).Msg("failed to check existing email")
		return nil, errors.NewInternalProviderError("erro ao verificar email")
	}

	if existing != nil {
		return nil, errors.NewDuplicatedEntityError("email já cadastrado")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("failed to hash password")
		return nil, errors.NewInternalError("erro ao gerar hash da senha")
	}

	user := &User{
		Email:         input.Email,
		PasswordHash:  string(hashedPassword),
		Name:          input.Name,
		IsActive:      true,
		EmailVerified: false,
	}

	createdUser, err := s.repo.Create(ctx, user)
	if err != nil {
		log.Error().Err(err).Msg("failed to create user")
		return nil, errors.NewInternalProviderError("erro ao criar usuário")
	}

	accountName := fmt.Sprintf("%s Workspace's", input.Name)
	_, err = s.accountService.CreateAccountWithOwner(ctx, createdUser.ID, accountName)
	if err != nil {
		log.Error().Err(err).Msg("failed to create account for user")
	}

	log.Info().
		Int64("user_id", createdUser.ID).
		Str("email", createdUser.Email).
		Msg("user created successfully")

	return createdUser.ToOutput(), nil
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (*dtos.UserOutput, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get user by id")
		return nil, errors.NewInternalProviderError("erro ao buscar usuário")
	}

	if user == nil {
		return nil, errors.NewNotFoundError("usuário não encontrado")
	}

	return user.ToOutput(), nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		log.Error().Err(err).Str("email", email).Msg("failed to get user by email")
		return nil, errors.NewInternalProviderError("erro ao buscar usuário")
	}

	return user, nil
}

func (s *userService) GetAllUsers(ctx context.Context, page, perPage int) (*dtos.PaginatedUsersOutput, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	users, total, err := s.repo.FindAll(ctx, page, perPage, "")
	if err != nil {
		log.Error().Err(err).Msg("failed to get all users")
		return nil, errors.NewInternalProviderError("erro ao buscar usuários")
	}

	userOutputs := make([]dtos.UserOutput, len(users))
	for i, user := range users {
		userOutputs[i] = *user.ToOutput()
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &dtos.PaginatedUsersOutput{
		Users:      userOutputs,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, input dtos.UpdateUserInput) (*dtos.UserOutput, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get user for update")
		return nil, errors.NewInternalProviderError("erro ao buscar usuário")
	}

	if user == nil {
		return nil, errors.NewNotFoundError("usuário não encontrado")
	}

	input.Sanitize()

	if input.Name != nil {
		user.Name = *input.Name
	}

	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}

	updated, err := s.repo.Update(ctx, user)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update user")
		return nil, errors.NewInternalProviderError("erro ao atualizar usuário")
	}

	log.Info().Int64("user_id", id).Msg("user updated successfully")

	return updated.ToOutput(), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get user for delete")
		return errors.NewInternalProviderError("erro ao buscar usuário")
	}

	if user == nil {
		return errors.NewNotFoundError("usuário não encontrado")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.NewNotFoundError("usuário não encontrado")
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to delete user")
		return errors.NewInternalProviderError("erro ao deletar usuário")
	}

	log.Info().Int64("user_id", id).Msg("user deleted successfully")

	return nil
}

func (s *userService) UpdateLastLogin(ctx context.Context, id int64) error {
	err := s.repo.UpdateLastLogin(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update last login")
		return err
	}

	return nil
}
