package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"kertas-kerja/internal/domain"
	"kertas-kerja/internal/dto"
)

type PohonKinerjaRepository struct {
	db *sqlx.DB
}

func NewPohonKinerjaRepository(db *sqlx.DB) *PohonKinerjaRepository {
	return &PohonKinerjaRepository{db: db}
}

func (r *PohonKinerjaRepository) ExistsById(ctx context.Context, id int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pohon_kinerja WHERE id = $1", id).Scan(&count)
	return count > 0, err
}

func (r *PohonKinerjaRepository) FindById(ctx context.Context, id int64) (*domain.PohonKinerja, error) {
	var p domain.PohonKinerja
	err := r.db.GetContext(ctx, &p, "SELECT * FROM pohon_kinerja WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PohonKinerjaRepository) FindAllTematik(ctx context.Context) ([]domain.PohonKinerja, error) {
	var result []domain.PohonKinerja
	err := r.db.SelectContext(ctx, &result,
		"SELECT * FROM pohon_kinerja WHERE jenis_pohon = 'TEMATIK' ORDER BY id")
	return result, err
}

func (r *PohonKinerjaRepository) FindByParentId(ctx context.Context, parentID int64) ([]domain.PohonKinerja, error) {
	var result []domain.PohonKinerja
	err := r.db.SelectContext(ctx, &result,
		"SELECT * FROM pohon_kinerja WHERE parent_id = $1", parentID)
	return result, err
}

// FindTreeNodes fetches a subtree rooted at rootId using a recursive CTE.
func (r *PohonKinerjaRepository) FindTreeNodes(ctx context.Context, rootID int64) ([]domain.PohonKinerja, error) {
	const sql = `
		WITH RECURSIVE hierarchy AS (
			SELECT * FROM pohon_kinerja WHERE id = $1
			UNION ALL
			SELECT p.* FROM pohon_kinerja p
			INNER JOIN hierarchy h ON p.parent_id = h.id
		)
		SELECT * FROM hierarchy`
	var result []domain.PohonKinerja
	err := r.db.SelectContext(ctx, &result, sql, rootID)
	return result, err
}

// FindTematikByTahun fetches TEMATIK nodes for a given year with nested indikators and targets.
func (r *PohonKinerjaRepository) FindTematikByTahun(ctx context.Context, tahun int) ([]dto.TematikItem, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, parent_id, nama_pohon, jenis_pohon, level_pohon, keterangan
		 FROM pohon_kinerja WHERE jenis_pohon = 'TEMATIK' AND tahun = $1 ORDER BY id`, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []dto.TematikItem
	for rows.Next() {
		var item dto.TematikItem
		if err := rows.Scan(&item.ID, &item.ParentID, &item.NamaPohon, &item.JenisPohon, &item.LevelPohon, &item.Keterangan); err != nil {
			return nil, err
		}
		item.Indikators, err = r.findIndikatorsByPohonId(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PohonKinerjaRepository) findIndikatorsByPohonId(ctx context.Context, pohonID int64) ([]dto.PohonIndikatorResponse, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, indikator, keterangan, tahun FROM indikator WHERE pohon_kinerja_id = $1`, pohonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []dto.PohonIndikatorResponse
	for rows.Next() {
		var ind dto.PohonIndikatorResponse
		if err := rows.Scan(&ind.ID, &ind.Indikator, &ind.Keterangan, &ind.Tahun); err != nil {
			return nil, err
		}
		ind.Targets, err = r.findTargetsByIndikatorId(ctx, ind.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, ind)
	}
	return result, rows.Err()
}

func (r *PohonKinerjaRepository) findTargetsByIndikatorId(ctx context.Context, indikatorID int64) ([]dto.PohonTargetResponse, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, nilai, satuan, tahun FROM target WHERE indikator_id = $1`, indikatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []dto.PohonTargetResponse
	for rows.Next() {
		var t dto.PohonTargetResponse
		if err := rows.Scan(&t.ID, &t.Nilai, &t.Satuan, &t.Tahun); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func (r *PohonKinerjaRepository) Save(ctx context.Context, p *domain.PohonKinerja) (*domain.PohonKinerja, error) {
	if p.ID != 0 {
		exists, err := r.ExistsById(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return p, r.Update(ctx, p)
		}
	}
	const sql = `INSERT INTO pohon_kinerja
		(parent_id, nama_pohon, keterangan, tahun, jenis_pohon, level_pohon, kode_opd, kode_pemda, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING *`
	var saved domain.PohonKinerja
	err := r.db.QueryRowxContext(ctx, sql,
		p.ParentID, p.NamaPohon, p.Keterangan, p.Tahun, string(p.JenisPohon),
		p.LevelPohon, p.KodeOpd, p.KodePemda, "DRAFT",
	).StructScan(&saved)
	return &saved, err
}

func (r *PohonKinerjaRepository) Update(ctx context.Context, p *domain.PohonKinerja) error {
	const sql = `UPDATE pohon_kinerja
		SET parent_id=$1, nama_pohon=$2, keterangan=$3, tahun=$4, jenis_pohon=$5,
		    level_pohon=$6, kode_opd=$7, kode_pemda=$8, status=$9
		WHERE id=$10`
	res, err := r.db.ExecContext(ctx, sql,
		p.ParentID, p.NamaPohon, p.Keterangan, p.Tahun, string(p.JenisPohon),
		p.LevelPohon, p.KodeOpd, p.KodePemda, p.Status, p.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("pohon kinerja ID %d tidak ditemukan", p.ID)
	}
	return nil
}

func (r *PohonKinerjaRepository) DeleteById(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM pohon_kinerja WHERE id = $1", id)
	return err
}

func (r *PohonKinerjaRepository) FindAllByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) ([]domain.PohonKinerja, error) {
	const sql = `SELECT * FROM pohon_kinerja WHERE kode_opd = $1 AND tahun = $2 ORDER BY level_pohon, id`
	var result []domain.PohonKinerja
	err := r.db.SelectContext(ctx, &result, sql, kodeOpd, tahun)
	return result, err
}

func (r *PohonKinerjaRepository) FindRootsByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) ([]domain.PohonKinerja, error) {
	const sql = `SELECT * FROM pohon_kinerja
		WHERE kode_opd = $1 AND tahun = $2 AND level_pohon = 0 AND parent_id IS NULL ORDER BY id`
	var result []domain.PohonKinerja
	err := r.db.SelectContext(ctx, &result, sql, kodeOpd, tahun)
	return result, err
}

func (r *PohonKinerjaRepository) CountByKodeOpdAndTahunGroupByLevel(ctx context.Context, kodeOpd string, tahun int) ([]dto.CountLevelDetail, error) {
	const sql = `
		SELECT
			level_pohon,
			jenis_pohon,
			SUM(CASE WHEN status = 'menunggu' THEN 1 ELSE 0 END)::int AS pending,
			SUM(CASE WHEN status IS NULL OR status = '' OR status != 'menunggu' THEN 1 ELSE 0 END)::int AS approved
		FROM pohon_kinerja
		WHERE kode_opd = $1 AND tahun = $2 AND level_pohon >= 4
		GROUP BY level_pohon, jenis_pohon
		ORDER BY level_pohon`
	var result []dto.CountLevelDetail
	err := r.db.SelectContext(ctx, &result, sql, kodeOpd, tahun)
	return result, err
}

func (r *PohonKinerjaRepository) CountTotalByKodeOpdAndTahun(ctx context.Context, kodeOpd string, tahun int) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM pohon_kinerja WHERE kode_opd = $1 AND tahun = $2", kodeOpd, tahun).Scan(&count)
	return count, err
}
