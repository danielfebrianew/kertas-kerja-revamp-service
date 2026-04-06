package domain

import "database/sql"

type Indikator struct {
	ID             int64          `db:"id"`
	PohonKinerjaID int64          `db:"pohon_kinerja_id"`
	Indikator      string         `db:"indikator"`
	Keterangan     sql.NullString `db:"keterangan"`
	Tahun          int            `db:"tahun"`
}
