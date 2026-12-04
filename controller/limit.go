package controller

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"pt.xyz_golang_mahbubi/model"
	"pt.xyz_golang_mahbubi/repository"
	"pt.xyz_golang_mahbubi/service"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// CREATE CUSTOMER LIMIT
func (c *Controller) CreateCustomerLimitController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.CreateLimitRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Request tidak valid",
		})
		return
	}

	limit, err := c.service.CreateCustomerLimitService(
		r.Context(),
		req,
	)

	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError

		// Duplicate customer_id + tenor_months
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			writeJSON(w, http.StatusConflict, map[string]interface{}{
				"success": false,
				"message": "Limit untuk konsumen dan tenor tersebut sudah tersedia",
			})
			return
		}

		// Customer tidak ditemukan
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			writeJSON(w, http.StatusNotFound, map[string]interface{}{
				"success": false,
				"message": "Konsumen tidak ditemukan",
			})
			return
		}

		if errors.Is(err, service.ErrInvalidCustomerID) ||
			errors.Is(err, service.ErrInvalidTenor) ||
			errors.Is(err, service.ErrInvalidLimit) {

			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal membuat customer limit",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Customer limit berhasil dibuat",
		"data":    limit,
	})
}

// GET ALL CUSTOMER LIMIT BY CUSTOMER ID
func (c *Controller) GetCustomerLimitsController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	customerID, err := strconv.ParseUint(
		mux.Vars(r)["customer_id"],
		10,
		64,
	)

	if err != nil || customerID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Customer ID tidak valid",
		})
		return
	}

	limits, err := c.service.GetCustomerLimitsService(
		r.Context(),
		customerID,
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal mengambil customer limit",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Data customer limit berhasil diambil",
		"data":    limits,
	})
}

// GET CUSTOMER LIMIT BY TENOR
func (c *Controller) GetCustomerLimitByTenorController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)

	customerID, errCustomer := strconv.ParseUint(
		vars["customer_id"],
		10,
		64,
	)

	tenor, errTenor := strconv.Atoi(vars["tenor"])

	if errCustomer != nil || customerID == 0 ||
		errTenor != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Parameter customer ID atau tenor tidak valid",
		})
		return
	}

	limit, err := c.service.GetCustomerLimitByTenorService(
		r.Context(),
		customerID,
		tenor,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]interface{}{
				"success": false,
				"message": "Customer limit tidak ditemukan",
			})
			return
		}

		if errors.Is(err, service.ErrInvalidTenor) {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal mengambil customer limit",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Customer limit berhasil ditemukan",
		"data":    limit,
	})
}

// UPDATE CUSTOMER LIMIT
func (c *Controller) UpdateCustomerLimitController(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.ParseUint(
		mux.Vars(r)["id"],
		10,
		64,
	)

	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Limit ID tidak valid",
		})
		return
	}

	var req model.UpdateLimitRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Request tidak valid",
		})
		return
	}

	err = c.service.UpdateCustomerLimitService(
		r.Context(),
		id,
		req,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]interface{}{
				"success": false,
				"message": "Customer limit tidak ditemukan",
			})
			return
		}

		if errors.Is(err, repository.ErrLimitBelowUsedAmount) {
			writeJSON(w, http.StatusConflict, map[string]interface{}{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		if errors.Is(err, service.ErrInvalidLimit) ||
			errors.Is(err, service.ErrInvalidLimitID) {

			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Gagal memperbarui customer limit",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Customer limit berhasil diperbarui",
	})
}
