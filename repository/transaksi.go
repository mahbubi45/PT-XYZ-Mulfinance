package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pt.xyz_golang_mahbubi/model"
)

type TransaksiRepository interface {
	CreateTransaksi(
		ctx context.Context,
		req model.CreateTransaksiRequest,
		contractNumber string,
	) (*model.Transaksi, error)

	GetAllTransaksi(ctx context.Context) ([]model.Transaksi, error)

	GetTransaksiByID(ctx context.Context, id uint64) (*model.Transaksi, error)
}

type transaksiRepository struct {
	db *sql.DB
}

func NewTransaksiRepository(db *sql.DB) TransaksiRepository {
	return &transaksiRepository{db: db}
}

// CREATE TRANSAKSI
func (r *transaksiRepository) CreateTransaksi(
	ctx context.Context,
	req model.CreateTransaksiRequest,
	contractNumber string,
) (*model.Transaksi, error) {

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	// 1. LOCK CUSTOMER LIMIT
	var limitAmount int64
	var usedAmount int64

	err = tx.QueryRowContext(ctx, `
		SELECT limit_amount, used_amount
		FROM customer_limits
		WHERE customer_id = ?
		AND tenor_months = ?
		FOR UPDATE
	`, req.CustomerID, req.TenorMonths).Scan(
		&limitAmount,
		&usedAmount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("customer limit untuk tenor tersebut tidak ditemukan")
		}
		return nil, err
	}

	// 2. VALIDASI LIMIT
	availableLimit := limitAmount - usedAmount

	if req.OTR > availableLimit {
		return nil, fmt.Errorf(
			"limit tidak mencukupi: tersedia %d, dibutuhkan %d",
			availableLimit,
			req.OTR,
		)
	}

	// 3. INSERT TRANSAKSI
	result, err := tx.ExecContext(ctx, `
		INSERT INTO transaksi (
			contract_number,
			customer_id,
			tenor_months,
			otr,
			admin_fee,
			installment_amount,
			interest_amount,
			asset_name,
			asset_category,
			transaction_channel,
			status,
			created_at,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'PENDING', NOW(), NOW())
	`,
		contractNumber,
		req.CustomerID,
		req.TenorMonths,
		req.OTR,
		req.AdminFee,
		req.InstallmentAmount,
		req.InterestAmount,
		req.AssetName,
		req.AssetCategory,
		req.TransactionChannel,
	)

	if err != nil {
		return nil, err
	}

	transactionID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// 4. UPDATE CUSTOMER LIMIT
	_, err = tx.ExecContext(ctx, `
		UPDATE customer_limits
		SET used_amount = used_amount + ?
		WHERE customer_id = ?
		AND tenor_months = ?
		AND used_amount + ? <= limit_amount
	`,
		req.OTR,
		req.CustomerID,
		req.TenorMonths,
		req.OTR,
	)

	if err != nil {
		return nil, err
	}

	// 5. COMMIT
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// 6. RETURN DATA
	transaksi := &model.Transaksi{
		ID:                 uint64(transactionID),
		ContractNumber:     contractNumber,
		CustomerID:         req.CustomerID,
		TenorMonths:        req.TenorMonths,
		OTR:                req.OTR,
		AdminFee:           req.AdminFee,
		InstallmentAmount:  req.InstallmentAmount,
		InterestAmount:     req.InterestAmount,
		AssetName:          req.AssetName,
		AssetCategory:      req.AssetCategory,
		TransactionChannel: req.TransactionChannel,
		Status:             "PENDING",
	}

	return transaksi, nil
}

// GET ALL TRANSAKSI
func (r *transaksiRepository) GetAllTransaksi(
	ctx context.Context,
) ([]model.Transaksi, error) {

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			contract_number,
			customer_id,
			tenor_months,
			otr,
			admin_fee,
			installment_amount,
			interest_amount,
			asset_name,
			asset_category,
			transaction_channel,
			status,
			created_at,
			updated_at
		FROM transaksi
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []model.Transaksi

	for rows.Next() {
		var t model.Transaksi

		err := rows.Scan(
			&t.ID,
			&t.ContractNumber,
			&t.CustomerID,
			&t.TenorMonths,
			&t.OTR,
			&t.AdminFee,
			&t.InstallmentAmount,
			&t.InterestAmount,
			&t.AssetName,
			&t.AssetCategory,
			&t.TransactionChannel,
			&t.Status,
			&t.CreatedAt,
			&t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

// GET TRANSAKSI BY ID
func (r *transaksiRepository) GetTransaksiByID(
	ctx context.Context,
	id uint64,
) (*model.Transaksi, error) {

	var t model.Transaksi

	err := r.db.QueryRowContext(ctx, `
		SELECT
			id,
			contract_number,
			customer_id,
			tenor_months,
			otr,
			admin_fee,
			installment_amount,
			interest_amount,
			asset_name,
			asset_category,
			transaction_channel,
			status,
			created_at,
			updated_at
		FROM transaksi
		WHERE id = ?
	`, id).Scan(
		&t.ID,
		&t.ContractNumber,
		&t.CustomerID,
		&t.TenorMonths,
		&t.OTR,
		&t.AdminFee,
		&t.InstallmentAmount,
		&t.InterestAmount,
		&t.AssetName,
		&t.AssetCategory,
		&t.TransactionChannel,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &t, nil
}
