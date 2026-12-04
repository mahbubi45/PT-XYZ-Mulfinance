package controller

func (s *Server) Routes() {

	router := s.R.PathPrefix("/api/v1").Subrouter()

	// konsumen
	router.HandleFunc(
		"/konsumen",
		s.Controller.CreateKonsumenController,
	).Methods("POST")

	// get all konsumen
	router.HandleFunc(
		"/konsumen",
		s.Controller.GetAllKonsumenController,
	).Methods("GET")

	// get all konsumen
	router.HandleFunc(
		"/konsumen/{id}",
		s.Controller.GetByIdKonsumenController,
	).Methods("GET")

	// Create customer limit
	router.HandleFunc(
		"/limits",
		s.Controller.CreateCustomerLimitController,
	).Methods("POST")

	// Get all limits by customer ID
	router.HandleFunc(
		"/limits/{customer_id}",
		s.Controller.GetCustomerLimitsController,
	).Methods("GET")

	// Get limit by customer ID and tenor
	router.HandleFunc(
		"/limits/{customer_id}/{tenor}",
		s.Controller.GetAllKonsumenController,
	).Methods("GET")

	// Update customer limit by limit ID
	router.HandleFunc(
		"/limits/{id}",
		s.Controller.UpdateCustomerLimitController,
	).Methods("PUT")

	// CREATE TRANSAKSI
	router.HandleFunc(
		"/transaksi",
		s.TransaksiController.CreateTransaksiController,
	).Methods("POST")

	// GET ALL TRANSAKSI
	router.HandleFunc(
		"/transaksi",
		s.TransaksiController.GetAllTransaksiController,
	).Methods("GET")

	// GET TRANSAKSI BY ID
	router.HandleFunc(
		"/transaksi/{id}",
		s.TransaksiController.GetTransaksiByIDController,
	).Methods("GET")

}
