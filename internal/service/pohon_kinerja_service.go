package service

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"kertas-kerja/internal/domain"
	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/repository"
)

type PohonKinerjaService struct {
	pohonRepo     *repository.PohonKinerjaRepository
	indikatorRepo *repository.IndikatorRepository
	targetRepo    *repository.TargetRepository
}

func NewPohonKinerjaService(
	pohonRepo *repository.PohonKinerjaRepository,
	indikatorRepo *repository.IndikatorRepository,
	targetRepo *repository.TargetRepository,
) *PohonKinerjaService {
	return &PohonKinerjaService{
		pohonRepo:     pohonRepo,
		indikatorRepo: indikatorRepo,
		targetRepo:    targetRepo,
	}
}

func (s *PohonKinerjaService) GetTreeById(ctx context.Context, id int64) (*dto.TreeResponse, error) {
	node, err := s.pohonRepo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Pohon Kinerja tidak ditemukan")
		}
		return nil, err
	}
	if node.ParentID != nil || node.LevelPohon != 0 {
		return nil, exception.NewBadRequestException(fmt.Sprintf("ID %d bukan id TEMATIK (Level 0).", id))
	}

	nodes, err := s.pohonRepo.FindTreeNodes(ctx, id)
	if err != nil {
		return nil, err
	}

	nodeMap, err := s.buildNodeMap(ctx, nodes)
	if err != nil {
		return nil, err
	}

	root := nodeMap[id]
	if root != nil {
		buildHierarchy(root, nodeMap)
	}
	return root, nil
}

func (s *PohonKinerjaService) GetOpdTreeByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) (*dto.OpdTreeResponse, error) {
	nodes, err := s.pohonRepo.FindAllByKodeOpdAndTahun(ctx, kodeOpd, tahun)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, exception.NewResourceNotFoundException("Data tidak ditemukan")
	}

	nodeMap, err := s.buildNodeMap(ctx, nodes)
	if err != nil {
		return nil, err
	}

	var roots []*dto.TreeResponse
	for _, p := range nodes {
		if p.ParentID == nil && p.LevelPohon == 0 {
			if n, ok := nodeMap[p.ID]; ok {
				roots = append(roots, n)
			}
		}
	}
	for _, root := range roots {
		buildHierarchy(root, nodeMap)
	}

	return &dto.OpdTreeResponse{KodeOpd: kodeOpd, Tahun: tahun, Roots: roots}, nil
}

func (s *PohonKinerjaService) GetStrategicListByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) ([]dto.TreeResponse, error) {
	nodes, err := s.pohonRepo.FindRootsByKodeOpdAndTahun(ctx, kodeOpd, tahun)
	if err != nil {
		return nil, err
	}
	result := make([]dto.TreeResponse, len(nodes))
	for i, p := range nodes {
		result[i] = mapToTreeResponse(p)
	}
	return result, nil
}

func (s *PohonKinerjaService) FindAllTematik(ctx context.Context, tahun int) (*dto.TematikWrapper, error) {
	items, err := s.pohonRepo.FindTematikByTahun(ctx, tahun)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []dto.TematikItem{}
	}
	return &dto.TematikWrapper{Tahun: tahun, List: items}, nil
}

func (s *PohonKinerjaService) Create(ctx context.Context, req dto.PohonKinerjaRequest) (*dto.DetailResponse, error) {
	if err := s.validateBusinessRules(ctx, req); err != nil {
		return nil, err
	}

	entity := &domain.PohonKinerja{
		ParentID:   req.ParentID,
		NamaPohon:  req.NamaPohon,
		Keterangan: toNullString(req.Keterangan),
		Tahun:      req.Tahun,
		JenisPohon: req.JenisPohon,
		LevelPohon: req.LevelPohon,
		KodeOpd:    toNullString(req.KodeOpd),
		KodePemda:  toNullString(req.KodePemda),
		Status:     toNullString("DRAFT"),
	}

	saved, err := s.pohonRepo.Save(ctx, entity)
	if err != nil {
		return nil, err
	}

	if err := s.saveIndikatorsAndTargets(ctx, saved.ID, req.Indikators); err != nil {
		return nil, err
	}

	res := mapToDetailResponse(*saved)
	return &res, nil
}

func (s *PohonKinerjaService) Update(ctx context.Context, id int64, req dto.PohonKinerjaRequest) (*dto.DetailResponse, error) {
	existing, err := s.pohonRepo.FindById(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.NewResourceNotFoundException("Pohon Kinerja tidak ditemukan")
		}
		return nil, err
	}

	// parentId is immutable
	if !int64PtrEqual(existing.ParentID, req.ParentID) {
		return nil, exception.NewBadRequestException("Mutasi struktur dilarang")
	}

	if err := s.validateBusinessRules(ctx, req); err != nil {
		return nil, err
	}
	if err := s.validateChildrenConsistency(ctx, id, req); err != nil {
		return nil, err
	}

	existing.NamaPohon = req.NamaPohon
	existing.Keterangan = toNullString(req.Keterangan)
	existing.Tahun = req.Tahun
	existing.JenisPohon = req.JenisPohon
	existing.LevelPohon = req.LevelPohon
	existing.KodeOpd = toNullString(req.KodeOpd)
	existing.KodePemda = toNullString(req.KodePemda)
	existing.Status = toNullString(req.Status)

	if _, err := s.pohonRepo.Save(ctx, existing); err != nil {
		return nil, err
	}

	if err := s.syncIndikators(ctx, id, req.Indikators); err != nil {
		return nil, err
	}

	res := mapToDetailResponse(*existing)
	return &res, nil
}

func (s *PohonKinerjaService) Delete(ctx context.Context, id int64) error {
	exists, err := s.pohonRepo.ExistsById(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewResourceNotFoundException("Pohon Kinerja tidak ditemukan")
	}
	return s.pohonRepo.DeleteById(ctx, id)
}

func (s *PohonKinerjaService) CountPohonByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) (*dto.CountPohonResponse, error) {
	total, err := s.pohonRepo.CountTotalByKodeOpdAndTahun(ctx, kodeOpd, tahun)
	if err != nil {
		return nil, err
	}
	details, err := s.pohonRepo.CountByKodeOpdAndTahunGroupByLevel(ctx, kodeOpd, tahun)
	if err != nil {
		return nil, err
	}
	if details == nil {
		details = []dto.CountLevelDetail{}
	}
	return &dto.CountPohonResponse{
		KodeOpd: kodeOpd,
		Tahun:   tahun,
		Total:   total,
		Details: details,
	}, nil
}

// --- Hierarchy building ---

func (s *PohonKinerjaService) buildNodeMap(ctx context.Context, nodes []domain.PohonKinerja) (map[int64]*dto.TreeResponse, error) {
	ids := make([]int64, len(nodes))
	for i, p := range nodes {
		ids[i] = p.ID
	}

	indikators, err := s.indikatorRepo.FindByPohonKinerjaIdIn(ctx, ids)
	if err != nil {
		return nil, err
	}

	indIDs := make([]int64, len(indikators))
	for i, ind := range indikators {
		indIDs[i] = ind.ID
	}

	targets, err := s.targetRepo.FindByIndikatorIdIn(ctx, indIDs)
	if err != nil {
		return nil, err
	}

	targetsByIndID := make(map[int64][]dto.PohonTargetResponse)
	for _, t := range targets {
		targetsByIndID[t.IndikatorID] = append(targetsByIndID[t.IndikatorID], dto.PohonTargetResponse{
			ID: t.ID, Nilai: t.Nilai, Satuan: t.Satuan.String, Tahun: t.Tahun,
		})
	}

	indsByPohonID := make(map[int64][]dto.PohonIndikatorResponse)
	for _, ind := range indikators {
		tDtos := targetsByIndID[ind.ID]
		if tDtos == nil {
			tDtos = []dto.PohonTargetResponse{}
		}
		indsByPohonID[ind.PohonKinerjaID] = append(indsByPohonID[ind.PohonKinerjaID],
			dto.PohonIndikatorResponse{
				ID: ind.ID, Indikator: ind.Indikator, Keterangan: ind.Keterangan.String,
				Tahun: ind.Tahun, Targets: tDtos,
			})
	}

	nodeMap := make(map[int64]*dto.TreeResponse, len(nodes))
	for _, p := range nodes {
		tr := mapToTreeResponse(p)
		inds := indsByPohonID[p.ID]
		if inds == nil {
			inds = []dto.PohonIndikatorResponse{}
		}
		tr.Indikator = inds
		nodeMap[p.ID] = &tr
	}
	return nodeMap, nil
}

func buildHierarchy(parent *dto.TreeResponse, allNodes map[int64]*dto.TreeResponse) {
	for _, candidate := range allNodes {
		if candidate.ParentID != nil && *candidate.ParentID == parent.ID {
			parent.Children = append(parent.Children, candidate)
			buildHierarchy(candidate, allNodes)
		}
	}
}

// --- Business rule validation ---

func (s *PohonKinerjaService) validateBusinessRules(ctx context.Context, req dto.PohonKinerjaRequest) error {
	if req.JenisPohon == domain.JenisOperationalN {
		if req.LevelPohon < 7 {
			return exception.NewBadRequestException("Level Operational_N min 7")
		}
	} else {
		expected, ok := domain.LevelMap[req.JenisPohon]
		if !ok || expected != req.LevelPohon {
			return exception.NewBadRequestException("Level tidak valid")
		}
	}

	if req.ParentID != nil {
		parent, err := s.pohonRepo.FindById(ctx, *req.ParentID)
		if err != nil {
			if err == sql.ErrNoRows {
				return exception.NewResourceNotFoundException("Parent tidak ditemukan")
			}
			return err
		}
		if req.KodeOpd != "" {
			if parent.KodeOpd.String == "" && parent.LevelPohon != 0 {
				return exception.NewBadRequestException("Hierarki OPD Salah")
			}
		}
	} else if req.LevelPohon != 0 {
		return exception.NewBadRequestException("Harus level 0")
	}
	return nil
}

func (s *PohonKinerjaService) validateChildrenConsistency(ctx context.Context, id int64, req dto.PohonKinerjaRequest) error {
	children, err := s.pohonRepo.FindByParentId(ctx, id)
	if err != nil {
		return err
	}
	for _, child := range children {
		valid := (req.LevelPohon == 0 && child.LevelPohon == 4) ||
			(child.LevelPohon == req.LevelPohon+1)
		if !valid && child.KodeOpd.String != "" {
			return exception.NewBadRequestException("Konflik level anak")
		}
	}
	return nil
}

// --- Indikator/Target sync ---

func (s *PohonKinerjaService) saveIndikatorsAndTargets(ctx context.Context, pohonID int64, requests []dto.PohonIndikatorRequest) error {
	for _, indReq := range requests {
		saved, err := s.indikatorRepo.Save(ctx, &domain.Indikator{
			PohonKinerjaID: pohonID,
			Indikator:      indReq.Indikator,
			Keterangan:     toNullString(indReq.Keterangan),
			Tahun:          indReq.Tahun,
		})
		if err != nil {
			return err
		}
		if err := s.syncTargets(ctx, saved.ID, indReq.Targets); err != nil {
			return err
		}
	}
	return nil
}

func (s *PohonKinerjaService) syncIndikators(ctx context.Context, pohonID int64, requests []dto.PohonIndikatorRequest) error {
	current, err := s.indikatorRepo.FindByPohonKinerjaId(ctx, pohonID)
	if err != nil {
		return err
	}

	reqIDs := make(map[int64]bool)
	for _, r := range requests {
		if r.ID != nil {
			reqIDs[*r.ID] = true
		}
	}

	// Delete removed indikators
	for _, ind := range current {
		if !reqIDs[ind.ID] {
			if err := s.targetRepo.DeleteByIndikatorId(ctx, ind.ID); err != nil {
				return err
			}
			if err := s.indikatorRepo.DeleteById(ctx, ind.ID); err != nil {
				return err
			}
		}
	}

	// Upsert remaining
	for _, req := range requests {
		ind := &domain.Indikator{PohonKinerjaID: pohonID, Indikator: req.Indikator, Keterangan: toNullString(req.Keterangan), Tahun: req.Tahun}
		if req.ID != nil {
			ind.ID = *req.ID
		}
		savedInd, err := s.indikatorRepo.Save(ctx, ind)
		if err != nil {
			return err
		}
		if err := s.syncTargets(ctx, savedInd.ID, req.Targets); err != nil {
			return err
		}
	}
	return nil
}

func (s *PohonKinerjaService) syncTargets(ctx context.Context, indID int64, requests []dto.PohonTargetRequest) error {
	current, err := s.targetRepo.FindByIndikatorId(ctx, indID)
	if err != nil {
		return err
	}

	reqIDs := make(map[int64]bool)
	for _, r := range requests {
		if r.ID != nil {
			reqIDs[*r.ID] = true
		}
	}

	for _, t := range current {
		if !reqIDs[t.ID] {
			if err := s.targetRepo.DeleteById(ctx, t.ID); err != nil {
				return err
			}
		}
	}

	for _, req := range requests {
		t := &domain.Target{IndikatorID: indID, Nilai: req.Nilai, Satuan: toNullString(req.Satuan), Tahun: req.Tahun}
		if req.ID != nil {
			t.ID = *req.ID
		}
		if _, err := s.targetRepo.Save(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

// --- Mapping helpers ---

func mapToTreeResponse(p domain.PohonKinerja) dto.TreeResponse {
	return dto.TreeResponse{
		ID:         p.ID,
		ParentID:   p.ParentID,
		NamaPohon:  p.NamaPohon,
		Keterangan: p.Keterangan.String,
		Tahun:      p.Tahun,
		JenisPohon: string(p.JenisPohon),
		LevelPohon: p.LevelPohon,
		Status:     p.Status.String,
		Indikator:  []dto.PohonIndikatorResponse{},
		Children:   []*dto.TreeResponse{},
	}
}

func mapToDetailResponse(p domain.PohonKinerja) dto.DetailResponse {
	return dto.DetailResponse{
		ID:         p.ID,
		ParentID:   p.ParentID,
		NamaPohon:  p.NamaPohon,
		Keterangan: p.Keterangan.String,
		Tahun:      p.Tahun,
		JenisPohon: p.JenisPohon,
		LevelPohon: p.LevelPohon,
		KodeOpd:    p.KodeOpd.String,
		KodePemda:  p.KodePemda.String,
		Status:     p.Status.String,
		Indikators: []dto.PohonIndikatorResponse{},
	}
}

// --- Utility ---

func int64PtrEqual(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
