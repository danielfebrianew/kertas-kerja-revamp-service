package dto

import "kertas-kerja/internal/domain"

// --- Request ---

type PohonKinerjaRequest struct {
	ParentID   *int64                  `json:"parentId"`
	NamaPohon  string                  `json:"namaPohon"  validate:"required"`
	Keterangan string                  `json:"keterangan"`
	Tahun      int                     `json:"tahun"      validate:"required"`
	JenisPohon domain.JenisPohon       `json:"jenisPohon" validate:"required"`
	LevelPohon int                     `json:"levelPohon"`
	KodeOpd    string                  `json:"kodeOpd"`
	KodePemda  string                  `json:"kodePemda"`
	Status     string                  `json:"status"`
	Indikators []PohonIndikatorRequest `json:"indikators"`
}

type PohonIndikatorRequest struct {
	ID         *int64               `json:"id"`
	Indikator  string               `json:"indikator"  validate:"required"`
	Keterangan string               `json:"keterangan"`
	Tahun      int                  `json:"tahun"      validate:"required"`
	Targets    []PohonTargetRequest `json:"targets"`
}

type PohonTargetRequest struct {
	ID     *int64  `json:"id"`
	Nilai  float64 `json:"nilai"  validate:"required"`
	Satuan string  `json:"satuan" validate:"required"`
	Tahun  int     `json:"tahun"  validate:"required"`
}

// --- Nested response DTOs ---

type PohonTargetResponse struct {
	ID     int64   `json:"id"`
	Nilai  float64 `json:"nilai"`
	Satuan string  `json:"satuan"`
	Tahun  int     `json:"tahun"`
}

type PohonIndikatorResponse struct {
	ID         int64                 `json:"id"`
	Indikator  string                `json:"indikator"`
	Keterangan string                `json:"keterangan"`
	Tahun      int                   `json:"tahun"`
	Targets    []PohonTargetResponse `json:"targets"`
}

// --- TreeResponse (recursive) ---

type TreeResponse struct {
	ID         int64                    `json:"id"`
	ParentID   *int64                   `json:"parentId"`
	NamaPohon  string                   `json:"namaPohon"`
	Keterangan string                   `json:"keterangan"`
	Tahun      int                      `json:"tahun"`
	JenisPohon string                   `json:"jenisPohon"`
	LevelPohon int                      `json:"levelPohon"`
	Status     string                   `json:"status"`
	Indikator  []PohonIndikatorResponse `json:"indikator"`
	Children   []*TreeResponse          `json:"children"`
}

// --- OpdTreeResponse ---

type OpdTreeResponse struct {
	KodeOpd string          `json:"kodeOpd"`
	Tahun   int             `json:"tahun"`
	Roots   []*TreeResponse `json:"roots"`
}

// --- TematikWrapper & TematikItem ---

type TematikWrapper struct {
	Tahun int           `json:"tahun"`
	List  []TematikItem `json:"list"`
}

type TematikItem struct {
	ID         int64                    `json:"id"`
	ParentID   *int64                   `json:"parentId"`
	NamaPohon  string                   `json:"namaPohon"`
	JenisPohon string                   `json:"jenisPohon"`
	LevelPohon int                      `json:"levelPohon"`
	Keterangan string                   `json:"keterangan"`
	Indikators []PohonIndikatorResponse `json:"indikators"`
}

// --- DetailResponse ---

type DetailResponse struct {
	ID         int64                    `json:"id"`
	ParentID   *int64                   `json:"parentId"`
	NamaPohon  string                   `json:"namaPohon"`
	Keterangan string                   `json:"keterangan"`
	Tahun      int                      `json:"tahun"`
	JenisPohon domain.JenisPohon        `json:"jenisPohon"`
	LevelPohon int                      `json:"levelPohon"`
	KodeOpd    string                   `json:"kodeOpd"`
	KodePemda  string                   `json:"kodePemda"`
	Status     string                   `json:"status"`
	Indikators []PohonIndikatorResponse `json:"indikators"`
}

// --- SimpleResponse ---

type SimpleResponse struct {
	ID         int64  `json:"id"`
	ParentID   *int64 `json:"parentId"`
	NamaPohon  string `json:"namaPohon"`
	Tahun      int    `json:"tahun"`
	JenisPohon string `json:"jenisPohon"`
	LevelPohon int    `json:"levelPohon"`
	KodeOpd    string `json:"kodeOpd"`
	KodePemda  string `json:"kodePemda"`
	Status     string `json:"status"`
}

// --- CountPohonResponse ---

type CountPohonResponse struct {
	KodeOpd string             `json:"kodeOpd"`
	Tahun   int                `json:"tahun"`
	Total   int                `json:"total"`
	Details []CountLevelDetail `json:"details"`
}

type CountLevelDetail struct {
	LevelPohon int    `json:"levelPohon" db:"level_pohon"`
	JenisPohon string `json:"jenisPohon" db:"jenis_pohon"`
	Pending    int    `json:"pending"    db:"pending"`
	Approved   int    `json:"approved"   db:"approved"`
}
