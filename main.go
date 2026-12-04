package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"pt.xyz_golang_mahbubi/controller"
	"pt.xyz_golang_mahbubi/repository"
	"pt.xyz_golang_mahbubi/service"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	server := controller.Server{}

	server.ConnectToDB(
		os.Getenv("NAME"),
		os.Getenv("PASSWORD"),
		os.Getenv("HOST"),
		os.Getenv("PORT"),
		os.Getenv("DBNAME"),
	)

	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewRepository(server.DB)
	svc := service.NewService(repo)
	ctrl := controller.NewController(svc)

	server.Controller = ctrl

	server.RunServer("8090")

}
