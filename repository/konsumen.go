package repository

import (
	"context"
	"database/sql"
	"errors"

	"pt.xyz_golang_mahbubi/model"
)

var ErrLimitBelowUsedAmount = errors.New(
	"limit baru tidak boleh lebih kecil dari limit yang sudah terpakai",
)

type Repository interface {
	CreateKonsumenRepository(ctx context.Context, k *model.Konsumen) error
	GetAllKonsumenRepository(ctx context.Context) ([]model.Konsumen, error)
	GetByIDKonsumenRepository(ctx context.Context, id uint64) (*model.Konsumen, error)

	// CUSTOMER LIMIT
	CreateCustomerLimitRepository(ctx context.Context, limit *model.CustomerLimit) error
	GetCustomerLimitsRepository(ctx context.Context, customerID uint64) ([]model.CustomerLimit, error)
	GetCustomerLimitByTenorRepository(ctx context.Context, customerID uint64, tenor int) (*model.CustomerLimit, error)
	UpdateCustomerLimitRepository(ctx context.Context, id uint64, limitAmount float64) error
}

type konsumenRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &konsumenRepository{db: db}
}

func (r *konsumenRepository) CreateKonsumenRepository(
	ctx context.Context,
	k *model.Konsumen,
) error {

	query := `
		INSERT INTO konsumen (
			nik,
			full_name,
			legal_name,
			tempat_lahir,
			tanggal_lahir,
			gaji,
			foto_ktp,
			foto_selfie
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		k.NIK,
		k.FullName,
		k.LegalName,
		k.TempatLahir,
		k.TanggalLahir.Format("2006-01-02"),
		k.Gaji,
		k.FotoKTP,
		k.FotoSelfie,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	k.ID = uint64(id)

	return nil
}

func (r *konsumenRepository) GetAllKonsumenRepository(
	ctx context.Context,
) ([]model.Konsumen, error) {

	query := `
		SELECT
			id,
			nik,
			full_name,
			legal_name,
			tempat_lahir,
			tanggal_lahir,
			gaji,
			foto_ktp,
			foto_selfie
		FROM konsumen
		ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var konsumens []model.Konsumen

	for rows.Next() {
		var k model.Konsumen

		err := rows.Scan(
			&k.ID,
			&k.NIK,
			&k.FullName,
			&k.LegalName,
			&k.TempatLahir,
			&k.TanggalLahir,
			&k.Gaji,
			&k.FotoKTP,
			&k.FotoSelfie,
		)

		if err != nil {
			return nil, err
		}

		konsumens = append(konsumens, k)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return konsumens, nil
}

func (r *konsumenRepository) GetByIDKonsumenRepository(
	ctx context.Context,
	id uint64,
) (*model.Konsumen, error) {

	query := `
		SELECT
			id,
			nik,
			full_name,
			legal_name,
			tempat_lahir,
			tanggal_lahir,
			gaji,
			foto_ktp,
			foto_selfie
		FROM konsumen
		WHERE id = ?
	`

	var k model.Konsumen

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&k.ID,
		&k.NIK,
		&k.FullName,
		&k.LegalName,
		&k.TempatLahir,
		&k.TanggalLahir,
		&k.Gaji,
		&k.FotoKTP,
		&k.FotoSelfie,
	)

	if err != nil {
		return nil, err
	}

	return &k, nil
}

// CREATE CUSTOMER LIMIT
func (r *konsumenRepository) CreateCustomerLimitRepository(
	ctx context.Context,
	limit *model.CustomerLimit,
) error {

	query := `
		INSERT INTO customer_limits (
			customer_id,
			tenor_months,
			limit_amount,
			used_amount
		)
		VALUES (?, ?, ?, 0)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		limit.CustomerID,
		limit.TenorMonths,
		limit.LimitAmount,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	limit.ID = uint64(id)
	limit.UsedAmount = 0
	limit.RemainingAmount = limit.LimitAmount

	return nil
}

// GET ALL CUSTOMER LIMIT BY CUSTOMER ID
func (r *konsumenRepository) GetCustomerLimitsRepository(
	ctx context.Context,
	customerID uint64,
) ([]model.CustomerLimit, error) {

	query := `
		SELECT
			id,
			customer_id,
			tenor_months,
			limit_amount,
			used_amount,
			(limit_amount - used_amount) AS remaining_amount,
			created_at,
			updated_at
		FROM customer_limits
		WHERE customer_id = ?
		ORDER BY tenor_months ASC
	`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	limits := make([]model.CustomerLimit, 0)

	for rows.Next() {
		var limit model.CustomerLimit

		err := rows.Scan(
			&limit.ID,
			&limit.CustomerID,
			&limit.TenorMonths,
			&limit.LimitAmount,
			&limit.UsedAmount,
			&limit.RemainingAmount,
			&limit.CreatedAt,
			&limit.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		limits = append(limits, limit)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return limits, nil
}

// GET CUSTOMER LIMIT BY TENOR
func (r *konsumenRepository) GetCustomerLimitByTenorRepository(
	ctx context.Context,
	customerID uint64,
	tenor int,
) (*model.CustomerLimit, error) {

	query := `
		SELECT
			id,
			customer_id,
			tenor_months,
			limit_amount,
			used_amount,
			(limit_amount - used_amount) AS remaining_amount,
			created_at,
			updated_at
		FROM customer_limits
		WHERE customer_id = ?
		AND tenor_months = ?
		LIMIT 1
	`

	var limit model.CustomerLimit

	err := r.db.QueryRowContext(
		ctx,
		query,
		customerID,
		tenor,
	).Scan(
		&limit.ID,
		&limit.CustomerID,
		&limit.TenorMonths,
		&limit.LimitAmount,
		&limit.UsedAmount,
		&limit.RemainingAmount,
		&limit.CreatedAt,
		&limit.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &limit, nil
}

// UPDATE CUSTOMER LIMIT
func (r *konsumenRepository) UpdateCustomerLimitRepository(
	ctx context.Context,
	id uint64,
	limitAmount float64,
) error {

	query := `
		UPDATE customer_limits
		SET limit_amount = ?
		WHERE id = ?
		AND used_amount <= ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		limitAmount,
		id,
		limitAmount,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		var exists int

		err := r.db.QueryRowContext(
			ctx,
			`SELECT 1 FROM customer_limits WHERE id = ?`,
			id,
		).Scan(&exists)

		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}

		if err != nil {
			return err
		}

		return ErrLimitBelowUsedAmount
	}

	return nil
}
