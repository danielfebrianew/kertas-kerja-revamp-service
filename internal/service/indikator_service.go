package service

import (
	"context"
	"database/sql"
	"fmt"

	"kertas-kerja/internal/domain"
	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/repository"
)

type IndikatorService struct {
	repo       *repository.IndikatorRepository
	targetRepo *repository.TargetRepository
	pohonRepo  *repository.PohonKinerjaRepository
}

func NewIndikatorService(
	repo *repository.IndikatorRepository,
	targetRepo *repository.TargetRepository,
	pohonRepo *repository.PohonKinerjaRepository,
) *IndikatorService {
	return &IndikatorService{repo: repo, targetRepo: targetRepo, pohonRepo: pohonRepo}
}

func (s *IndikatorService) FindAll(ctx context.Context) ([]dto.IndikatorResponse, error) {
	inds, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	targets, err := s.targetRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildResponses(inds, targets), nil
}

func (s *IndikatorService) FindByPohonId(ctx context.Context, pohonID int64) ([]dto.IndikatorResponse, error) {
	inds, err := s.repo.FindByPohonKinerjaId(ctx, pohonID)
	if err != nil {
		return nil, err
	}
	targets, err := s.targetRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildResponses(inds, targets), nil
}

func (s *IndikatorService) FindById(ctx context.Context, id int64) (*dto.IndikatorResponse, error) {
	ind, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Indikator tidak ditemukan")
		}
		return nil, err
	}
	targets, err := s.targetRepo.FindByIndikatorId(ctx, id)
	if err != nil {
		return nil, err
	}
	res := mapIndikatorResponse(*ind, targets)
	return &res, nil
}

func (s *IndikatorService) Create(ctx context.Context, req dto.IndikatorRequest) (*dto.IndikatorResponse, error) {
	exists, err := s.pohonRepo.ExistsById(ctx, req.PohonKinerjaID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, exception.NewResourceNotFoundException(
			fmt.Sprintf("Pohon Kinerja dengan ID %d tidak ditemukan", req.PohonKinerjaID))
	}
	ind := &domain.Indikator{
		PohonKinerjaID: req.PohonKinerjaID,
		Indikator:      req.Indikator,
		Keterangan:     toNullString(req.Keterangan),
		Tahun:          req.Tahun,
	}
	saved, err := s.repo.Save(ctx, ind)
	if err != nil {
		return nil, err
	}
	res := mapIndikatorResponse(*saved, nil)
	return &res, nil
}

func (s *IndikatorService) Update(ctx context.Context, id int64, req dto.IndikatorRequest) (*dto.IndikatorResponse, error) {
	existing, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Indikator tidak ditemukan")
		}
		return nil, err
	}
	ind := &domain.Indikator{
		ID:             id,
		PohonKinerjaID: existing.PohonKinerjaID,
		Indikator:      req.Indikator,
		Keterangan:     toNullString(req.Keterangan),
		Tahun:          req.Tahun,
	}
	if err := s.repo.Update(ctx, ind); err != nil {
		return nil, err
	}
	targets, err := s.targetRepo.FindByIndikatorId(ctx, id)
	if err != nil {
		return nil, err
	}
	res := mapIndikatorResponse(*ind, targets)
	return &res, nil
}

func (s *IndikatorService) Delete(ctx context.Context, id int64) error {
	_, err := s.repo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return exception.NewResourceNotFoundException("Indikator tidak ditemukan")
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *IndikatorService) buildResponses(inds []domain.Indikator, targets []domain.Target) []dto.IndikatorResponse {
	targetMap := make(map[int64][]domain.Target)
	for _, t := range targets {
		targetMap[t.IndikatorID] = append(targetMap[t.IndikatorID], t)
	}
	result := make([]dto.IndikatorResponse, len(inds))
	for i, ind := range inds {
		result[i] = mapIndikatorResponse(ind, targetMap[ind.ID])
	}
	return result
}

func mapIndikatorResponse(ind domain.Indikator, targets []domain.Target) dto.IndikatorResponse {
	tDtos := make([]dto.TargetResponse, len(targets))
	for i, t := range targets {
		tDtos[i] = mapTarget(t)
	}
	return dto.IndikatorResponse{
		ID:             ind.ID,
		PohonKinerjaID: ind.PohonKinerjaID,
		Indikator:      ind.Indikator,
		Keterangan:     ind.Keterangan.String,
		Tahun:          ind.Tahun,
		Targets:        tDtos,
	}
}
