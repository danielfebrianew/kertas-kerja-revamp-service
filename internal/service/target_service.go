package service

import (
	"context"
	"database/sql"
	"kertas-kerja/internal/domain"
	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/repository"
)

type TargetService struct {
	repo          *repository.TargetRepository
	indikatorRepo *repository.IndikatorRepository
}

func NewTargetService(repo *repository.TargetRepository, indikatorRepo *repository.IndikatorRepository) *TargetService {
	return &TargetService{repo: repo, indikatorRepo: indikatorRepo}
}

func (s *TargetService) FindAll(ctx context.Context) ([]dto.TargetResponse, error) {
	targets, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return mapTargets(targets), nil
}

func (s *TargetService) FindByIndikatorId(ctx context.Context, indikatorID int64) ([]dto.TargetResponse, error) {
	targets, err := s.repo.FindByIndikatorId(ctx, indikatorID)
	if err != nil {
		return nil, err
	}
	return mapTargets(targets), nil
}

func (s *TargetService) FindById(ctx context.Context, id int64) (*dto.TargetResponse, error) {
	t, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Target tidak ditemukan")
		}
		return nil, err
	}
	res := mapTarget(*t)
	return &res, nil
}

func (s *TargetService) Create(ctx context.Context, req dto.TargetRequest) (*dto.TargetResponse, error) {
	exists, err := s.indikatorRepo.ExistsById(ctx, req.IndikatorID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, exception.NewResourceNotFoundException(
			"Indikator dengan ID " + itoa(req.IndikatorID) + " tidak ditemukan")
	}
	t := &domain.Target{
		IndikatorID: req.IndikatorID,
		Nilai:       req.Nilai,
		Satuan:      toNullString(req.Satuan),
		Tahun:       req.Tahun,
	}
	saved, err := s.repo.Save(ctx, t)
	if err != nil {
		return nil, err
	}
	res := mapTarget(*saved)
	return &res, nil
}

func (s *TargetService) Update(ctx context.Context, id int64, req dto.TargetRequest) (*dto.TargetResponse, error) {
	_, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Target tidak ditemukan")
		}
		return nil, err
	}
	t := &domain.Target{
		ID:          id,
		IndikatorID: req.IndikatorID,
		Nilai:       req.Nilai,
		Satuan:      toNullString(req.Satuan),
		Tahun:       req.Tahun,
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	res := mapTarget(*t)
	return &res, nil
}

func (s *TargetService) Delete(ctx context.Context, id int64) error {
	_, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return exception.NewResourceNotFoundException("Target tidak ditemukan")
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

func mapTarget(t domain.Target) dto.TargetResponse {
	return dto.TargetResponse{
		ID:          t.ID,
		IndikatorID: t.IndikatorID,
		Nilai:       t.Nilai,
		Satuan:      t.Satuan.String,
		Tahun:       t.Tahun,
	}
}

func mapTargets(targets []domain.Target) []dto.TargetResponse {
	result := make([]dto.TargetResponse, len(targets))
	for i, t := range targets {
		result[i] = mapTarget(t)
	}
	return result
}
