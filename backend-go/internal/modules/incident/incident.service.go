package incident

import (
	"context"
	"database/sql"
	"time"

	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/incident/dtos"
	"incident-commander/pkg/errors"
)

type IncidentService interface {
	CreateIncident(ctx context.Context, accountID, userID int64, input dtos.CreateIncidentInput) (*dtos.IncidentOutput, error)
	GetIncidentByID(ctx context.Context, id int64) (*dtos.IncidentWithUsersOutput, error)
	GetIncidentsByAccountID(ctx context.Context, accountID int64, page, perPage int) (*dtos.PaginatedIncidentsOutput, error)
	GetIncidentsByAccountIDFiltered(ctx context.Context, accountID int64, page, perPage int, filters dtos.GetAllIncidentsInput) (*dtos.PaginatedIncidentsOutput, error)
	UpdateIncident(ctx context.Context, id, userID int64, input dtos.UpdateIncidentInput) (*dtos.IncidentOutput, error)
	DeleteIncident(ctx context.Context, id, userID int64) error
}

type incidentService struct {
	repo IncidentRepository
}

func NewIncidentService(repo IncidentRepository) IncidentService {
	return &incidentService{repo: repo}
}

func (s *incidentService) CreateIncident(ctx context.Context, accountID, userID int64, input dtos.CreateIncidentInput) (*dtos.IncidentOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	incident := &Incident{
		AccountID:   accountID,
		Title:       input.Title,
		Description: input.Description,
		Status:      "open",
		Priority:    input.Priority,
		CreatedBy:   userID,
		AssignedTo:  input.AssignedTo,
	}

	incident, err := s.repo.Create(ctx, incident)
	if err != nil {
		log.Error().Err(err).Msg("failed to create incident")
		return nil, errors.NewInternalProviderError("erro ao criar incidente")
	}

	log.Info().
		Int64("incident_id", incident.ID).
		Int64("account_id", accountID).
		Msg("incident created successfully")

	return &dtos.IncidentOutput{
		ID:          incident.ID,
		AccountID:   incident.AccountID,
		Title:       incident.Title,
		Description: incident.Description,
		Status:      incident.Status,
		Priority:    incident.Priority,
		CreatedBy:   incident.CreatedBy,
		AssignedTo:  incident.AssignedTo,
		ResolvedAt:  incident.ResolvedAt,
		ClosedAt:    incident.ClosedAt,
		CreatedAt:   incident.CreatedAt,
		UpdatedAt:   incident.UpdatedAt,
	}, nil
}

func (s *incidentService) GetIncidentByID(ctx context.Context, id int64) (*dtos.IncidentWithUsersOutput, error) {
	incident, err := s.repo.FindByIDWithUsers(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get incident")
		return nil, errors.NewInternalProviderError("erro ao buscar incidente")
	}

	if incident == nil {
		return nil, errors.NewNotFoundError("incidente não encontrado")
	}

	return incident, nil
}

func (s *incidentService) GetIncidentsByAccountID(ctx context.Context, accountID int64, page, perPage int) (*dtos.PaginatedIncidentsOutput, error) {
	incidents, total, err := s.repo.FindByAccountIDWithUsers(ctx, accountID, page, perPage)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get incidents")
		return nil, errors.NewInternalProviderError("erro ao buscar incidentes")
	}

	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

	return &dtos.PaginatedIncidentsOutput{
		Incidents:  incidents,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *incidentService) GetIncidentsByAccountIDFiltered(ctx context.Context, accountID int64, page, perPage int, filters dtos.GetAllIncidentsInput) (*dtos.PaginatedIncidentsOutput, error) {
	filters.GetDefaultValues()

	incidents, total, err := s.repo.FindByAccountIDWithUsersFiltered(ctx, accountID, page, perPage, filters)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to get incidents with filters")
		return nil, errors.NewInternalProviderError("erro ao buscar incidentes")
	}

	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

	return &dtos.PaginatedIncidentsOutput{
		Incidents:  incidents,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *incidentService) UpdateIncident(ctx context.Context, id, userID int64, input dtos.UpdateIncidentInput) (*dtos.IncidentOutput, error) {
	input.Sanitize()

	if err := input.Validate(); err != nil {
		return nil, errors.NewValidationError("dados inválidos: " + err.Error())
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get incident for update")
		return nil, errors.NewInternalProviderError("erro ao buscar incidente")
	}

	if existing == nil {
		return nil, errors.NewNotFoundError("incidente não encontrado")
	}

	if input.Title != nil {
		existing.Title = *input.Title
	}
	if input.Description != nil {
		existing.Description = *input.Description
	}
	if input.Status != nil {
		existing.Status = *input.Status

		now := time.Now()
		if *input.Status == "resolved" && existing.ResolvedAt == nil {
			existing.ResolvedAt = &now
		}
		if *input.Status == "closed" && existing.ClosedAt == nil {
			existing.ClosedAt = &now
		}
	}
	if input.Priority != nil {
		existing.Priority = *input.Priority
	}
	if input.AssignedTo != nil {
		existing.AssignedTo = input.AssignedTo
	}

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update incident")
		return nil, errors.NewInternalProviderError("erro ao atualizar incidente")
	}

	if updated == nil {
		return nil, errors.NewNotFoundError("incidente não encontrado")
	}

	log.Info().
		Int64("incident_id", id).
		Msg("incident updated successfully")

	return &dtos.IncidentOutput{
		ID:          updated.ID,
		AccountID:   updated.AccountID,
		Title:       updated.Title,
		Description: updated.Description,
		Status:      updated.Status,
		Priority:    updated.Priority,
		CreatedBy:   updated.CreatedBy,
		AssignedTo:  updated.AssignedTo,
		ResolvedAt:  updated.ResolvedAt,
		ClosedAt:    updated.ClosedAt,
		CreatedAt:   updated.CreatedAt,
		UpdatedAt:   updated.UpdatedAt,
	}, nil
}

func (s *incidentService) DeleteIncident(ctx context.Context, id, userID int64) error {
	incident, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to get incident for delete")
		return errors.NewInternalProviderError("erro ao buscar incidente")
	}

	if incident == nil {
		return errors.NewNotFoundError("incidente não encontrado")
	}

	if incident.CreatedBy != userID {
		return errors.NewForbiddenError("você não tem permissão para deletar este incidente")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.NewNotFoundError("incidente não encontrado")
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to delete incident")
		return errors.NewInternalProviderError("erro ao deletar incidente")
	}

	log.Info().Int64("incident_id", id).Msg("incident deleted successfully")

	return nil
}
