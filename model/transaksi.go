package model

import "time"

type CreateTransaksiRequest struct {
	CustomerID         uint64 `json:"customer_id"`
	TenorMonths        int    `json:"tenor_months"`
	OTR                int64  `json:"otr"`
	AdminFee           int64  `json:"admin_fee"`
	InstallmentAmount  int64  `json:"installment_amount"`
	InterestAmount     int64  `json:"interest_amount"`
	AssetName          string `json:"asset_name"`
	AssetCategory      string `json:"asset_category"`
	TransactionChannel string `json:"transaction_channel"`
}

type Transaksi struct {
	ID                 uint64    `json:"id"`
	ContractNumber     string    `json:"contract_number"`
	CustomerID         uint64    `json:"customer_id"`
	TenorMonths        int       `json:"tenor_months"`
	OTR                int64     `json:"otr"`
	AdminFee           int64     `json:"admin_fee"`
	InstallmentAmount  int64     `json:"installment_amount"`
	InterestAmount     int64     `json:"interest_amount"`
	AssetName          string    `json:"asset_name"`
	AssetCategory      string    `json:"asset_category"`
	TransactionChannel string    `json:"transaction_channel"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
