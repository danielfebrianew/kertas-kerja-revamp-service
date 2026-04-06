package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"kertas-kerja/internal/domain"
)

type TargetRepository struct {
	db *sqlx.DB
}

func NewTargetRepository(db *sqlx.DB) *TargetRepository {
	return &TargetRepository{db: db}
}

func (r *TargetRepository) FindAll(ctx context.Context) ([]domain.Target, error) {
	var targets []domain.Target
	err := r.db.SelectContext(ctx, &targets, "SELECT * FROM target")
	return targets, err
}

func (r *TargetRepository) FindById(ctx context.Context, id int64) (*domain.Target, error) {
	var t domain.Target
	err := r.db.GetContext(ctx, &t, "SELECT * FROM target WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TargetRepository) ExistsById(ctx context.Context, id int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM target WHERE id = $1", id).Scan(&count)
	return count > 0, err
}

func (r *TargetRepository) FindByIndikatorId(ctx context.Context, indikatorID int64) ([]domain.Target, error) {
	var targets []domain.Target
	err := r.db.SelectContext(ctx, &targets, "SELECT * FROM target WHERE indikator_id = $1", indikatorID)
	return targets, err
}

func (r *TargetRepository) FindByIndikatorIdIn(ctx context.Context, indikatorIDs []int64) ([]domain.Target, error) {
	if len(indikatorIDs) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In("SELECT * FROM target WHERE indikator_id IN (?)", indikatorIDs)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	var targets []domain.Target
	err = r.db.SelectContext(ctx, &targets, query, args...)
	return targets, err
}

func (r *TargetRepository) Save(ctx context.Context, t *domain.Target) (*domain.Target, error) {
	if t.ID != 0 {
		exists, err := r.ExistsById(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return t, r.Update(ctx, t)
		}
	}
	const sql = `INSERT INTO target (indikator_id, nilai, satuan, tahun)
                 VALUES ($1, $2, $3, $4) RETURNING *`
	var saved domain.Target
	err := r.db.QueryRowxContext(ctx, sql, t.IndikatorID, t.Nilai, t.Satuan, t.Tahun).StructScan(&saved)
	return &saved, err
}

func (r *TargetRepository) Update(ctx context.Context, t *domain.Target) error {
	const sql = `UPDATE target SET indikator_id=$1, nilai=$2, satuan=$3, tahun=$4 WHERE id=$5`
	res, err := r.db.ExecContext(ctx, sql, t.IndikatorID, t.Nilai, t.Satuan, t.Tahun, t.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("target ID %d tidak ditemukan", t.ID)
	}
	return nil
}

func (r *TargetRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM target WHERE id = $1", id)
	return err
}

func (r *TargetRepository) DeleteById(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM target WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("target ID %d tidak ditemukan", id)
	}
	return nil
}

func (r *TargetRepository) DeleteByIndikatorId(ctx context.Context, indikatorID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM target WHERE indikator_id = $1", indikatorID)
	return err
}
