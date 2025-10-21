package account

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/account/dtos"
	"incident-commander/pkg/errors"
)

type AccountService interface {
	CreateAccount(ctx context.Context, userID int64, input dtos.CreateAccountInput) (*dtos.AccountOutput, error)
	CreateAccountWithOwner(ctx context.Context, userID int64, name string) (*dtos.AccountOutput, error)
	GetAccountByID(ctx context.Context, id int64) (*dtos.AccountOutput, error)
	GetAccountsByUserID(ctx context.Context, userID int64, page, perPage int) (*dtos.PaginatedAccountsOutput, error)
	UpdateAccount(ctx context.Context, id, userID int64, input dtos.UpdateAccountInput) (*dtos.AccountOutput, error)
	DeleteAccount(ctx context.Context, id, userID int64) error
	AddMember(ctx context.Context, accountID, userID int64, input dtos.AddMemberInput) (*dtos.MemberOutput, error)
	GetMembers(ctx context.Context, accountID int64) ([]dtos.UserMemberOutput, error)
	UpdateMemberRole(ctx context.Context, accountID, memberUserID, requestingUserID int64, input dtos.UpdateMemberRoleInput) (*dtos.MemberOutput, error)
	RemoveMember(ctx context.Context, accountID, memberUserID, requestingUserID int64) error
}

type accountService struct {
	repo AccountRepository
}

func NewAccountService(repo AccountRepository) AccountService {
	return &accountService{repo: repo}
}

func (s *accountService) CreateAccount(ctx context.Context, userID int64, input dtos.CreateAccountInput) (*dtos.AccountOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	slug := generateSlug(input.Name)

	existing, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, errors.NewInternalProviderError("erro ao verificar slug")
	}

	if existing != nil {
		slug = fmt.Sprintf("%s-%d", slug, existing.ID)
	}

	account := &Account{
		Name:        input.Name,
		Slug:        &slug,
		Description: input.Description,
		IsActive:    true,
		OwnerID:     userID,
	}

	created, err := s.repo.Create(ctx, account)
	if err != nil {
		log.Error().Err(err).Msg("failed to create account")
		return nil, errors.NewInternalProviderError("erro ao criar conta")
	}

	member := &AccountMember{
		AccountID: created.ID,
		UserID:    userID,
		Role:      "owner",
	}

	_, err = s.repo.CreateMember(ctx, member)
	if err != nil {
		log.Error().Err(err).Msg("failed to create account member")
	}

	log.Info().Int64("account_id", created.ID).Msg("account created successfully")

	return created.ToOutput(), nil
}

func (s *accountService) CreateAccountWithOwner(ctx context.Context, userID int64, name string) (*dtos.AccountOutput, error) {
	input := dtos.CreateAccountInput{
		Name: name,
	}
	return s.CreateAccount(ctx, userID, input)
}

func (s *accountService) GetAccountByID(ctx context.Context, id int64) (*dtos.AccountOutput, error) {
	account, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get account by id")
		return nil, errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return nil, errors.NewNotFoundError("conta não encontrada")
	}

	return account.ToOutput(), nil
}

func (s *accountService) GetAccountsByUserID(ctx context.Context, userID int64, page, perPage int) (*dtos.PaginatedAccountsOutput, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	accounts, total, err := s.repo.FindByUserID(ctx, userID, page, perPage)
	if err != nil {
		log.Error().Err(err).Msg("failed to get accounts by user id")
		return nil, errors.NewInternalProviderError("erro ao buscar contas")
	}

	accountOutputs := make([]dtos.AccountOutput, len(accounts))
	for i, account := range accounts {
		accountOutputs[i] = *account.ToOutput()
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &dtos.PaginatedAccountsOutput{
		Accounts:   accountOutputs,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *accountService) UpdateAccount(ctx context.Context, id, userID int64, input dtos.UpdateAccountInput) (*dtos.AccountOutput, error) {
	account, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get account for update")
		return nil, errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return nil, errors.NewNotFoundError("conta não encontrada")
	}

	if account.OwnerID != userID {
		return nil, errors.NewForbiddenError("você não tem permissão para atualizar esta conta")
	}

	input.Sanitize()

	if input.Name != nil {
		account.Name = *input.Name
		slug := generateSlug(account.Name)
		account.Slug = &slug
	}

	if input.Description != nil {
		account.Description = input.Description
	}

	if input.IsActive != nil {
		account.IsActive = *input.IsActive
	}

	updated, err := s.repo.Update(ctx, account)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update account")
		return nil, errors.NewInternalProviderError("erro ao atualizar conta")
	}

	log.Info().Int64("account_id", id).Msg("account updated successfully")

	return updated.ToOutput(), nil
}

func (s *accountService) DeleteAccount(ctx context.Context, id, userID int64) error {
	account, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get account for delete")
		return errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return errors.NewNotFoundError("conta não encontrada")
	}

	if account.OwnerID != userID {
		return errors.NewForbiddenError("você não tem permissão para deletar esta conta")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.NewNotFoundError("conta não encontrada")
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to delete account")
		return errors.NewInternalProviderError("erro ao deletar conta")
	}

	log.Info().Int64("account_id", id).Msg("account deleted successfully")

	return nil
}

func (s *accountService) AddMember(ctx context.Context, accountID, userID int64, input dtos.AddMemberInput) (*dtos.MemberOutput, error) {
	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get account")
		return nil, errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return nil, errors.NewNotFoundError("conta não encontrada")
	}

	requestingMember, err := s.repo.FindMember(ctx, accountID, userID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check membership")
		return nil, errors.NewInternalProviderError("erro ao verificar permissão")
	}

	if requestingMember == nil {
		return nil, errors.NewForbiddenError("você não tem permissão para adicionar membros nesta conta")
	}

	if requestingMember.Role != "owner" && requestingMember.Role != "admin" {
		return nil, errors.NewForbiddenError("você não tem permissão para adicionar membros")
	}

	existingMember, err := s.repo.FindMember(ctx, accountID, input.UserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check existing membership")
		return nil, errors.NewInternalProviderError("erro ao verificar membro")
	}

	if existingMember != nil {
		return nil, errors.NewDuplicatedEntityError("usuário já é membro desta conta")
	}

	newMember := &AccountMember{
		AccountID: accountID,
		UserID:    input.UserID,
		Role:      input.Role,
	}

	newMember, err = s.repo.CreateMember(ctx, newMember)
	if err != nil {
		log.Error().Err(err).Msg("failed to create member")
		return nil, errors.NewInternalProviderError("erro ao adicionar membro")
	}

	log.Info().
		Int64("account_id", accountID).
		Int64("user_id", input.UserID).
		Str("role", input.Role).
		Msg("member added successfully")

	return &dtos.MemberOutput{
		ID:        newMember.ID,
		AccountID: newMember.AccountID,
		UserID:    newMember.UserID,
		Role:      newMember.Role,
		CreatedAt: newMember.CreatedAt,
	}, nil
}

func (s *accountService) GetMembers(ctx context.Context, accountID int64) ([]dtos.UserMemberOutput, error) {
	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get account")
		return nil, errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return nil, errors.NewNotFoundError("conta não encontrada")
	}

	members, err := s.repo.FindMembersWithUsers(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get members")
		return nil, errors.NewInternalProviderError("erro ao buscar membros")
	}

	return members, nil
}

func (s *accountService) UpdateMemberRole(ctx context.Context, accountID, memberUserID, requestingUserID int64, input dtos.UpdateMemberRoleInput) (*dtos.MemberOutput, error) {
	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get account")
		return nil, errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return nil, errors.NewNotFoundError("conta não encontrada")
	}

	requestingMember, err := s.repo.FindMember(ctx, accountID, requestingUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check membership")
		return nil, errors.NewInternalProviderError("erro ao verificar permissão")
	}

	if requestingMember == nil {
		return nil, errors.NewForbiddenError("você não tem permissão para atualizar membros nesta conta")
	}

	if requestingMember.Role != "owner" {
		return nil, errors.NewForbiddenError("apenas o dono da conta pode atualizar roles")
	}

	member, err := s.repo.FindMember(ctx, accountID, memberUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check member")
		return nil, errors.NewInternalProviderError("erro ao buscar membro")
	}

	if member == nil {
		return nil, errors.NewNotFoundError("membro não encontrado")
	}

	updatedMember, err := s.repo.UpdateMemberRole(ctx, accountID, memberUserID, input.Role)
	if err != nil {
		log.Error().Err(err).Msg("failed to update member role")
		return nil, errors.NewInternalProviderError("erro ao atualizar role do membro")
	}

	log.Info().
		Int64("account_id", accountID).
		Int64("user_id", memberUserID).
		Str("new_role", input.Role).
		Msg("member role updated successfully")

	return &dtos.MemberOutput{
		ID:        updatedMember.ID,
		AccountID: updatedMember.AccountID,
		UserID:    updatedMember.UserID,
		Role:      updatedMember.Role,
		CreatedAt: updatedMember.CreatedAt,
	}, nil
}

func (s *accountService) RemoveMember(ctx context.Context, accountID, memberUserID, requestingUserID int64) error {
	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get account")
		return errors.NewInternalProviderError("erro ao buscar conta")
	}

	if account == nil {
		return errors.NewNotFoundError("conta não encontrada")
	}

	requestingMember, err := s.repo.FindMember(ctx, accountID, requestingUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check membership")
		return errors.NewInternalProviderError("erro ao verificar permissão")
	}

	if requestingMember == nil {
		return errors.NewForbiddenError("você não tem permissão para remover membros desta conta")
	}

	member, err := s.repo.FindMember(ctx, accountID, memberUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to check member")
		return errors.NewInternalProviderError("erro ao buscar membro")
	}

	if member == nil {
		return errors.NewNotFoundError("membro não encontrado")
	}

	if requestingMember.Role != "owner" {
		return errors.NewForbiddenError("apenas o dono da conta pode remover membros")
	}

	if member.Role == "owner" {
		return errors.NewForbiddenError("não é possível remover o dono da conta")
	}

	err = s.repo.DeleteMember(ctx, accountID, memberUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to remove member")
		return errors.NewInternalProviderError("erro ao remover membro")
	}

	log.Info().
		Int64("account_id", accountID).
		Int64("user_id", memberUserID).
		Msg("member removed successfully")

	return nil
}
