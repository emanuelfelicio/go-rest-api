package main

import (
	"log"

	"github.com/emanuelfelicio/go-rest-api/controller"
	"github.com/emanuelfelicio/go-rest-api/db"
	"github.com/emanuelfelicio/go-rest-api/repository"
	"github.com/emanuelfelicio/go-rest-api/routes"
	"github.com/emanuelfelicio/go-rest-api/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("error in load .env")
	}

	database := db.Conn()
	repo := repository.NewBookRepository(database)
	service := service.NewBookService(repo)
	controller := controller.NewBookController(service)

	router := gin.Default()

	api := router.Group("/api")
	routes.InitRoutes(api, controller)

	router.Run(":8080")
}
