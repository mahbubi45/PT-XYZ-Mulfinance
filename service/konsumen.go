package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"pt.xyz_golang_mahbubi/model"
	"pt.xyz_golang_mahbubi/repository"
)

var (
	ErrInvalidCustomerID = errors.New("customer ID tidak valid")
	ErrInvalidLimitID    = errors.New("limit ID tidak valid")
	ErrInvalidTenor      = errors.New("tenor harus 1, 2, 3, atau 6 bulan")
	ErrInvalidLimit      = errors.New("limit amount harus lebih besar dari 0")
)

type Service interface {
	CreateKonsumenService(ctx context.Context,
		req model.CreateKonsumenRequest) (*model.Konsumen, error)

	// GET ALL KONSUMEN
	GetAllKonsumenService(
		ctx context.Context,
	) ([]model.Konsumen, error)

	// GET BY ID KONSUMEN
	GetByIdKonsumenService(
		ctx context.Context,
		id uint64,
	) (*model.Konsumen, error)
	// CUSTOMER LIMIT
	CreateCustomerLimitService(
		ctx context.Context,
		req model.CreateLimitRequest,
	) (*model.CustomerLimit, error)

	GetCustomerLimitsService(
		ctx context.Context,
		customerID uint64,
	) ([]model.CustomerLimit, error)

	GetCustomerLimitByTenorService(
		ctx context.Context,
		customerID uint64,
		tenor int,
	) (*model.CustomerLimit, error)

	UpdateCustomerLimitService(
		ctx context.Context,
		id uint64,
		req model.UpdateLimitRequest,
	) error
}

type konsumenService struct {
	repository repository.Repository
}

func NewService(repository repository.Repository) Service {
	return &konsumenService{
		repository: repository,
	}
}

func (s *konsumenService) CreateKonsumenService(
	ctx context.Context,
	req model.CreateKonsumenRequest,
) (*model.Konsumen, error) {

	req.NIK = strings.TrimSpace(req.NIK)
	req.FullName = strings.TrimSpace(req.FullName)
	req.LegalName = strings.TrimSpace(req.LegalName)
	req.TempatLahir = strings.TrimSpace(req.TempatLahir)

	if len(req.NIK) != 16 {
		return nil, errors.New("NIK harus 16 digit")
	}

	for _, c := range req.NIK {
		if c < '0' || c > '9' {
			return nil, errors.New("NIK hanya boleh angka")
		}
	}

	if req.FullName == "" || req.LegalName == "" || req.TempatLahir == "" {
		return nil, errors.New("data konsumen wajib diisi")
	}

	if req.Gaji < 0 {
		return nil, errors.New("gaji tidak boleh negatif")
	}

	tanggalLahir, err := time.Parse("2006-01-02", req.TanggalLahir)
	if err != nil {
		return nil, errors.New("format tanggal lahir harus YYYY-MM-DD")
	}

	if tanggalLahir.After(time.Now()) {
		return nil, errors.New("tanggal lahir tidak boleh di masa depan")
	}

	k := &model.Konsumen{
		NIK:          req.NIK,
		FullName:     req.FullName,
		LegalName:    req.LegalName,
		TempatLahir:  req.TempatLahir,
		TanggalLahir: tanggalLahir,
		Gaji:         req.Gaji,
		FotoKTP:      req.FotoKTP,
		FotoSelfie:   req.FotoSelfie,
	}

	err = s.repository.CreateKonsumenRepository(ctx, k)
	if err != nil {
		return nil, err
	}

	return k, nil
}

// GET ALL KONSUMEN
func (s *konsumenService) GetAllKonsumenService(
	ctx context.Context,
) ([]model.Konsumen, error) {
	return s.repository.GetAllKonsumenRepository(ctx)
}

// GET BY ID KONSUMEN
func (s *konsumenService) GetByIdKonsumenService(
	ctx context.Context,
	id uint64,
) (*model.Konsumen, error) {
	return s.repository.GetByIDKonsumenRepository(ctx, id)
}

func validateTenor(tenor int) bool {
	switch tenor {
	case 1, 2, 3, 6:
		return true
	default:
		return false
	}
}

// CREATE CUSTOMER LIMIT
func (s *konsumenService) CreateCustomerLimitService(
	ctx context.Context,
	req model.CreateLimitRequest,
) (*model.CustomerLimit, error) {

	if req.CustomerID == 0 {
		return nil, ErrInvalidCustomerID
	}

	if !validateTenor(req.TenorMonths) {
		return nil, ErrInvalidTenor
	}

	if req.LimitAmount <= 0 {
		return nil, ErrInvalidLimit
	}

	limit := &model.CustomerLimit{
		CustomerID:  req.CustomerID,
		TenorMonths: req.TenorMonths,
		LimitAmount: req.LimitAmount,
		UsedAmount:  0,
	}

	err := s.repository.CreateCustomerLimitRepository(ctx, limit)
	if err != nil {
		return nil, err
	}

	return limit, nil
}

// GET ALL CUSTOMER LIMIT
func (s *konsumenService) GetCustomerLimitsService(
	ctx context.Context,
	customerID uint64,
) ([]model.CustomerLimit, error) {

	if customerID == 0 {
		return nil, ErrInvalidCustomerID
	}

	limits, err := s.repository.GetCustomerLimitsRepository(
		ctx,
		customerID,
	)
	if err != nil {
		return nil, err
	}

	return limits, nil
}

// GET CUSTOMER LIMIT BY TENOR
func (s *konsumenService) GetCustomerLimitByTenorService(
	ctx context.Context,
	customerID uint64,
	tenor int,
) (*model.CustomerLimit, error) {

	if customerID == 0 {
		return nil, ErrInvalidCustomerID
	}

	if !validateTenor(tenor) {
		return nil, ErrInvalidTenor
	}

	limit, err := s.repository.GetCustomerLimitByTenorRepository(
		ctx,
		customerID,
		tenor,
	)
	if err != nil {
		return nil, err
	}

	return limit, nil
}

// UPDATE CUSTOMER LIMIT
func (s *konsumenService) UpdateCustomerLimitService(
	ctx context.Context,
	id uint64,
	req model.UpdateLimitRequest,
) error {

	if id == 0 {
		return ErrInvalidLimitID
	}

	if req.LimitAmount <= 0 {
		return ErrInvalidLimit
	}

	err := s.repository.UpdateCustomerLimitRepository(
		ctx,
		id,
		req.LimitAmount,
	)
	if err != nil {
		if errors.Is(err, repository.ErrLimitBelowUsedAmount) {
			return err
		}

		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			return err
		}

		return fmt.Errorf("gagal memperbarui customer limit: %w", err)
	}

	return nil
}
