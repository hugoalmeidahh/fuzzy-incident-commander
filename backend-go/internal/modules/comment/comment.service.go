package comment

import (
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/comment/dtos"
	"incident-commander/pkg/errors"
)

type CommentService interface {
	CreateComment(ctx context.Context, incidentID, userID int64, input dtos.CreateCommentInput) (*dtos.CommentOutput, error)
	GetCommentByID(ctx context.Context, id int64) (*dtos.CommentWithUserOutput, error)
	GetCommentsByIncidentID(ctx context.Context, incidentID int64, page, perPage int) (*dtos.PaginatedCommentsOutput, error)
	UpdateComment(ctx context.Context, id, userID int64, input dtos.UpdateCommentInput) (*dtos.CommentOutput, error)
	DeleteComment(ctx context.Context, id, userID int64) error
}

type commentService struct {
	repo CommentRepository
}

func NewCommentService(repo CommentRepository) CommentService {
	return &commentService{repo: repo}
}

func (s *commentService) CreateComment(ctx context.Context, incidentID, userID int64, input dtos.CreateCommentInput) (*dtos.CommentOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	comment := &Comment{
		IncidentID: incidentID,
		UserID:     userID,
		Content:    input.Content,
	}

	comment, err := s.repo.Create(ctx, comment)
	if err != nil {
		log.Error().Err(err).Msg("failed to create comment")
		return nil, errors.NewInternalProviderError("erro ao criar comentário")
	}

	log.Info().
		Int64("comment_id", comment.ID).
		Int64("incident_id", incidentID).
		Msg("comment created successfully")

	return &dtos.CommentOutput{
		ID:         comment.ID,
		IncidentID: comment.IncidentID,
		UserID:     comment.UserID,
		Content:    comment.Content,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
	}, nil
}

func (s *commentService) GetCommentByID(ctx context.Context, id int64) (*dtos.CommentWithUserOutput, error) {
	comment, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get comment")
		return nil, errors.NewInternalProviderError("erro ao buscar comentário")
	}

	if comment == nil {
		return nil, errors.NewNotFoundError("comentário não encontrado")
	}

	comments, _, err := s.repo.FindByIncidentIDWithUsers(ctx, comment.IncidentID, 1, 1000)
	if err != nil {
		log.Error().Err(err).Msg("failed to get comment with user")
		return nil, errors.NewInternalProviderError("erro ao buscar comentário")
	}

	for _, c := range comments {
		if c.ID == id {
			return &c, nil
		}
	}

	return nil, errors.NewNotFoundError("comentário não encontrado")
}

func (s *commentService) GetCommentsByIncidentID(ctx context.Context, incidentID int64, page, perPage int) (*dtos.PaginatedCommentsOutput, error) {
	comments, total, err := s.repo.FindByIncidentIDWithUsers(ctx, incidentID, page, perPage)
	if err != nil {
		log.Error().Err(err).Int64("incident_id", incidentID).Msg("failed to get comments")
		return nil, errors.NewInternalProviderError("erro ao buscar comentários")
	}

	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

	return &dtos.PaginatedCommentsOutput{
		Comments:   comments,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *commentService) UpdateComment(ctx context.Context, id, userID int64, input dtos.UpdateCommentInput) (*dtos.CommentOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get comment for update")
		return nil, errors.NewInternalProviderError("erro ao buscar comentário")
	}

	if existing == nil {
		return nil, errors.NewNotFoundError("comentário não encontrado")
	}

	if existing.UserID != userID {
		return nil, errors.NewForbiddenError("você não tem permissão para atualizar este comentário")
	}

	existing.Content = input.Content

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update comment")
		return nil, errors.NewInternalProviderError("erro ao atualizar comentário")
	}

	if updated == nil {
		return nil, errors.NewNotFoundError("comentário não encontrado")
	}

	log.Info().
		Int64("comment_id", id).
		Msg("comment updated successfully")

	return &dtos.CommentOutput{
		ID:         updated.ID,
		IncidentID: updated.IncidentID,
		UserID:     updated.UserID,
		Content:    updated.Content,
		CreatedAt:  updated.CreatedAt,
		UpdatedAt:  updated.UpdatedAt,
	}, nil
}

func (s *commentService) DeleteComment(ctx context.Context, id, userID int64) error {
	comment, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get comment for delete")
		return errors.NewInternalProviderError("erro ao buscar comentário")
	}

	if comment == nil {
		return errors.NewNotFoundError("comentário não encontrado")
	}

	if comment.UserID != userID {
		return errors.NewForbiddenError("você não tem permissão para deletar este comentário")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.NewNotFoundError("comentário não encontrado")
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to delete comment")
		return errors.NewInternalProviderError("erro ao deletar comentário")
	}

	log.Info().Int64("comment_id", id).Msg("comment deleted successfully")

	return nil
}
