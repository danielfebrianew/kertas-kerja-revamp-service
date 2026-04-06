package domain

import "database/sql"

type JenisPohon string

const (
	JenisTematik          JenisPohon = "TEMATIK"
	JenisSubTematik       JenisPohon = "SUB_TEMATIK"
	JenisSubSubTematik    JenisPohon = "SUB_SUB_TEMATIK"
	JenisSuperSubTematik  JenisPohon = "SUPER_SUB_TEMATIK"
	JenisStrategicPemda   JenisPohon = "STRATEGIC_PEMDA"
	JenisStrategicOpd     JenisPohon = "STRATEGIC_OPD"
	JenisTacticalPemda    JenisPohon = "TACTICAL_PEMDA"
	JenisTacticalOpd      JenisPohon = "TACTICAL_OPD"
	JenisOperationalPemda JenisPohon = "OPERATIONAL_PEMDA"
	JenisOperationalOpd   JenisPohon = "OPERATIONAL_OPD"
	JenisOperationalN     JenisPohon = "OPERATIONAL_N"
)

// LevelMap maps each JenisPohon to its fixed level.
// OPERATIONAL_N is min 7 and is handled separately in validation.
var LevelMap = map[JenisPohon]int{
	JenisTematik:          0,
	JenisSubTematik:       1,
	JenisSubSubTematik:    2,
	JenisSuperSubTematik:  3,
	JenisStrategicPemda:   4,
	JenisStrategicOpd:     4,
	JenisTacticalPemda:    5,
	JenisTacticalOpd:      5,
	JenisOperationalPemda: 6,
	JenisOperationalOpd:   6,
	JenisOperationalN:     7,
}

type PohonKinerja struct {
	ID         int64          `db:"id"`
	ParentID   *int64         `db:"parent_id"`
	NamaPohon  string         `db:"nama_pohon"`
	Keterangan sql.NullString `db:"keterangan"`
	Tahun      int            `db:"tahun"`
	JenisPohon JenisPohon     `db:"jenis_pohon"`
	LevelPohon int            `db:"level_pohon"`
	KodeOpd    sql.NullString `db:"kode_opd"`
	KodePemda  sql.NullString `db:"kode_pemda"`
	Status     sql.NullString `db:"status"`
}
