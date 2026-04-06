package domain

import "database/sql"

type Target struct {
	ID          int64          `db:"id"`
	IndikatorID int64          `db:"indikator_id"`
	Nilai       float64        `db:"nilai"`
	Satuan      sql.NullString `db:"satuan"`
	Tahun       int            `db:"tahun"`
}
