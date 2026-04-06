package dto

// IndikatorRequest is the request body for creating/updating an Indikator.
type IndikatorRequest struct {
	PohonKinerjaID int64  `json:"pohonKinerjaId" validate:"required"`
	Indikator      string `json:"indikator"      validate:"required"`
	Keterangan     string `json:"keterangan"`
	Tahun          int    `json:"tahun"          validate:"required"`
}

// IndikatorResponse is the response DTO for an Indikator with its Targets.
type IndikatorResponse struct {
	ID             int64            `json:"id"`
	PohonKinerjaID int64            `json:"pohonKinerjaId"`
	Indikator      string           `json:"indikator"`
	Keterangan     string           `json:"keterangan"`
	Tahun          int              `json:"tahun"`
	Targets        []TargetResponse `json:"targets"`
}
