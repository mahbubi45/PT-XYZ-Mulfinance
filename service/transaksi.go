package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"pt.xyz_golang_mahbubi/model"
	"pt.xyz_golang_mahbubi/repository"
)

type TransaksiService interface {
	CreateTransaksiService(
		ctx context.Context,
		req model.CreateTransaksiRequest,
	) (*model.Transaksi, error)

	GetAllTransaksiService(
		ctx context.Context,
	) ([]model.Transaksi, error)

	GetTransaksiByIDService(
		ctx context.Context,
		id uint64,
	) (*model.Transaksi, error)
}

type transaksiService struct {
	repository repository.TransaksiRepository
}

func NewTransaksiService(
	repo repository.TransaksiRepository,
) TransaksiService {
	return &transaksiService{
		repository: repo,
	}
}

// GENERATE CONTRACT NUMBER
func generateContractNumber() (string, error) {
	randomBytes := make([]byte, 8)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return "XYZ-" + hex.EncodeToString(randomBytes), nil
}

// CREATE TRANSAKSI
func (s *transaksiService) CreateTransaksiService(
	ctx context.Context,
	req model.CreateTransaksiRequest,
) (*model.Transaksi, error) {

	if req.CustomerID == 0 {
		return nil, errors.New("customer_id wajib diisi")
	}

	if req.OTR <= 0 {
		return nil, errors.New("OTR harus lebih dari 0")
	}

	if req.AdminFee < 0 || req.InstallmentAmount < 0 || req.InterestAmount < 0 {
		return nil, errors.New("nilai biaya tidak boleh negatif")
	}

	if req.TenorMonths != 1 &&
		req.TenorMonths != 2 &&
		req.TenorMonths != 3 &&
		req.TenorMonths != 6 {
		return nil, errors.New("tenor harus 1, 2, 3, atau 6 bulan")
	}

	if req.AssetName == "" {
		return nil, errors.New("nama asset wajib diisi")
	}

	if req.AssetCategory != "WHITE_GOODS" &&
		req.AssetCategory != "MOTOR" &&
		req.AssetCategory != "MOBIL" {
		return nil, errors.New("kategori asset tidak valid")
	}

	if req.TransactionChannel != "PT_XYZ" &&
		req.TransactionChannel != "ECOMMERCE" &&
		req.TransactionChannel != "DEALER" {
		return nil, errors.New("transaction channel tidak valid")
	}

	contractNumber, err := generateContractNumber()
	if err != nil {
		return nil, fmt.Errorf("gagal generate contract number: %w", err)
	}

	return s.repository.CreateTransaksi(
		ctx,
		req,
		contractNumber,
	)
}

// GET ALL
func (s *transaksiService) GetAllTransaksiService(
	ctx context.Context,
) ([]model.Transaksi, error) {

	return s.repository.GetAllTransaksi(ctx)
}

// GET BY ID
func (s *transaksiService) GetTransaksiByIDService(
	ctx context.Context,
	id uint64,
) (*model.Transaksi, error) {

	if id == 0 {
		return nil, errors.New("id transaksi tidak valid")
	}

	return s.repository.GetTransaksiByID(ctx, id)
}
