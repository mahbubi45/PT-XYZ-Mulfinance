package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"pt.xyz_golang_mahbubi/model"
	"pt.xyz_golang_mahbubi/service"
)

type TransaksiController struct {
	service service.TransaksiService
}

func NewTransaksiController(s service.TransaksiService) *TransaksiController {
	return &TransaksiController{
		service: s,
	}
}

// CREATE TRANSAKSI
func (h *TransaksiController) CreateTransaksiController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.CreateTransaksiRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	transaksi, err := h.service.CreateTransaksiService(
		r.Context(),
		req,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Transaksi berhasil dibuat",
		"data":    transaksi,
	})
}

// GET ALL TRANSAKSI
func (h *TransaksiController) GetAllTransaksiController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data, err := h.service.GetAllTransaksiService(r.Context())

	if err != nil {
		http.Error(w, "Gagal mengambil data transaksi", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Berhasil mengambil data transaksi",
		"data":    data,
	})
}

// GET TRANSAKSI BY ID
func (h *TransaksiController) GetTransaksiByIDController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.ParseUint(
		mux.Vars(r)["id"],
		10,
		64,
	)

	if err != nil || id == 0 {
		http.Error(w, "ID transaksi tidak valid", http.StatusBadRequest)
		return
	}

	data, err := h.service.GetTransaksiByIDService(
		r.Context(),
		id,
	)

	if err != nil {
		http.Error(w, "Transaksi tidak ditemukan", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Berhasil mengambil detail transaksi",
		"data":    data,
	})
}
