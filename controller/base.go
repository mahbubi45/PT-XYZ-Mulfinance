package controller

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"pt.xyz_golang_mahbubi/service"
)

type Server struct {
	DB                  *sql.DB
	R                   *mux.Router
	Controller          *Controller
	TransaksiController *TransaksiController
}

func NewServer(
	db *sql.DB,
	konsumenService service.Service,
	transaksiService service.TransaksiService,
) *Server {

	return &Server{
		DB:                  db,
		R:                   mux.NewRouter(),
		Controller:          NewController(konsumenService),
		TransaksiController: NewTransaksiController(transaksiService),
	}
}
func (s *Server) ConnectToDB(userName, password, host, port, dbname string) error {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		userName, password, host, port, dbname,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to ping database: %v", err)
	}

	s.DB = db

	log.Println("Database connection successful! 📌📌")
	return nil
}
func (s *Server) RunServer(port string) {

	log.Println("Checking Server dependencies... 📌📌")

	if s.R == nil {
		log.Println("Router is NIL, initializing... 📌📌")
		s.R = mux.NewRouter()
	}

	if s.Controller == nil {
		log.Fatal("Controller is NIL!")
	}

	log.Println("Router initialized:", s.R != nil)
	log.Println("Controller initialized:", s.Controller != nil)

	s.Routes()

	log.Println("Server is running on port:", port)

	log.Fatal(http.ListenAndServe(":"+port, s.R))
}
