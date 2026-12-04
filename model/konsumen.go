package model

import "time"

type Konsumen struct {
	ID           uint64    `json:"id"`
	NIK          string    `json:"nik"`
	FullName     string    `json:"full_name"`
	LegalName    string    `json:"legal_name"`
	TempatLahir  string    `json:"tempat_lahir"`
	TanggalLahir time.Time `json:"tanggal_lahir"`
	Gaji         float64   `json:"gaji"`
	FotoKTP      *string   `json:"foto_ktp"`
	FotoSelfie   *string   `json:"foto_selfie"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateKonsumenRequest struct {
	NIK          string  `json:"nik"`
	FullName     string  `json:"full_name"`
	LegalName    string  `json:"legal_name"`
	TempatLahir  string  `json:"tempat_lahir"`
	TanggalLahir string  `json:"tanggal_lahir"`
	Gaji         float64 `json:"gaji"`
	FotoKTP      *string `json:"foto_ktp"`
	FotoSelfie   *string `json:"foto_selfie"`
}
