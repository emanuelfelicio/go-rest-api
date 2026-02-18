package routes

import (
	"github.com/emanuelfelicio/go-rest-api/controller"
	"github.com/gin-gonic/gin"
)

func InitRoutes(router *gin.RouterGroup, controller controller.BookController) {
	router.GET("/books", controller.FindAll)
	router.GET("/books/:id", controller.FindByID)
	router.POST("/books", controller.Create)
	router.PUT("/books/:id", controller.Update)
	router.DELETE("/books/:id", controller.Delete)
}
