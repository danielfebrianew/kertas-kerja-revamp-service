package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"kertas-kerja/internal/domain"
)

type IndikatorRepository struct {
	db *sqlx.DB
}

func NewIndikatorRepository(db *sqlx.DB) *IndikatorRepository {
	return &IndikatorRepository{db: db}
}

func (r *IndikatorRepository) FindAll(ctx context.Context) ([]domain.Indikator, error) {
	var result []domain.Indikator
	err := r.db.SelectContext(ctx, &result, "SELECT * FROM indikator")
	return result, err
}

func (r *IndikatorRepository) FindById(ctx context.Context, id int64) (*domain.Indikator, error) {
	var ind domain.Indikator
	err := r.db.GetContext(ctx, &ind, "SELECT * FROM indikator WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &ind, nil
}

func (r *IndikatorRepository) ExistsById(ctx context.Context, id int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM indikator WHERE id = $1", id).Scan(&count)
	return count > 0, err
}

func (r *IndikatorRepository) FindByPohonKinerjaId(ctx context.Context, pohonID int64) ([]domain.Indikator, error) {
	var result []domain.Indikator
	err := r.db.SelectContext(ctx, &result, "SELECT * FROM indikator WHERE pohon_kinerja_id = $1", pohonID)
	return result, err
}

func (r *IndikatorRepository) FindByPohonKinerjaIdIn(ctx context.Context, pohonIDs []int64) ([]domain.Indikator, error) {
	if len(pohonIDs) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In("SELECT * FROM indikator WHERE pohon_kinerja_id IN (?)", pohonIDs)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	var result []domain.Indikator
	err = r.db.SelectContext(ctx, &result, query, args...)
	return result, err
}

func (r *IndikatorRepository) Save(ctx context.Context, ind *domain.Indikator) (*domain.Indikator, error) {
	if ind.ID != 0 {
		exists, err := r.ExistsById(ctx, ind.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return ind, r.Update(ctx, ind)
		}
	}
	const sql = `INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
                 VALUES ($1, $2, $3, $4) RETURNING *`
	var saved domain.Indikator
	err := r.db.QueryRowxContext(ctx, sql, ind.PohonKinerjaID, ind.Indikator, ind.Keterangan, ind.Tahun).StructScan(&saved)
	return &saved, err
}

func (r *IndikatorRepository) Update(ctx context.Context, ind *domain.Indikator) error {
	const sql = `UPDATE indikator
                 SET pohon_kinerja_id=$1, indikator=$2, keterangan=$3, tahun=$4
                 WHERE id=$5`
	res, err := r.db.ExecContext(ctx, sql, ind.PohonKinerjaID, ind.Indikator, ind.Keterangan, ind.Tahun, ind.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("indikator ID %d tidak ditemukan", ind.ID)
	}
	return nil
}

func (r *IndikatorRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM indikator WHERE id = $1", id)
	return err
}

func (r *IndikatorRepository) DeleteById(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM indikator WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("indikator ID %d tidak ditemukan", id)
	}
	return nil
}
