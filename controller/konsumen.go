package controller

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"

	"pt.xyz_golang_mahbubi/model"
	"pt.xyz_golang_mahbubi/service"
)

type Controller struct {
	service service.Service
}

func NewController(service service.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) CreateKonsumenController(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.CreateKonsumenRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Request tidak valid",
		})
		return
	}

	konsumen, err := c.service.CreateKonsumenService(r.Context(), req)

	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			writeJSON(w, http.StatusConflict, map[string]interface{}{
				"success": false,
				"message": "NIK sudah terdaftar",
			})
			return
		}

		if err.Error() == "NIK harus 16 digit" ||
			err.Error() == "NIK hanya boleh angka" ||
			err.Error() == "data konsumen wajib diisi" ||
			err.Error() == "gaji tidak boleh negatif" ||
			err.Error() == "format tanggal lahir harus YYYY-MM-DD" ||
			err.Error() == "tanggal lahir tidak boleh di masa depan" {

			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal membuat data konsumen",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Konsumen berhasil dibuat",
		"data":    konsumen,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// GET ALL KONSUMEN
func (c *Controller) GetAllKonsumenController(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	konsumens, err := c.service.GetAllKonsumenService(r.Context())

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal mengambil data konsumen",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Data konsumen berhasil diambil",
		"data":    konsumens,
	})
}

// GET BY ID KONSUMEN
func (c *Controller) GetByIdKonsumenController(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil ID dari URL
	idParam := mux.Vars(r)["id"]

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "ID konsumen tidak valid",
		})
		return
	}

	// Panggil service Get By ID
	konsumen, err := c.service.GetByIdKonsumenService(
		r.Context(),
		id,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]interface{}{
				"success": false,
				"message": "Data konsumen tidak ditemukan",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal mengambil data konsumen",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Data konsumen berhasil ditemukan",
		"data":    konsumen,
	})
}
