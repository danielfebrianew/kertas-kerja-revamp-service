package dto

// TargetRequest is the request body for creating/updating a Target.
type TargetRequest struct {
	IndikatorID int64   `json:"indikatorId" validate:"required"`
	Nilai       float64 `json:"nilai"       validate:"required"`
	Satuan      string  `json:"satuan"      validate:"required"`
	Tahun       int     `json:"tahun"       validate:"required"`
}

// TargetResponse is the response DTO for a Target.
type TargetResponse struct {
	ID          int64   `json:"id"`
	IndikatorID int64   `json:"indikatorId"`
	Nilai       float64 `json:"nilai"`
	Satuan      string  `json:"satuan"`
	Tahun       int     `json:"tahun"`
}
