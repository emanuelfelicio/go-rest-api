package controller

import (
	"net/http"
	"strconv"

	"github.com/emanuelfelicio/go-rest-api/entity"
	"github.com/emanuelfelicio/go-rest-api/service"
	"github.com/gin-gonic/gin"

	customerrors "github.com/emanuelfelicio/go-rest-api/customerrors" // Added import
)

type bookController struct {
	service service.BookService
}

func NewBookController(bookService service.BookService) BookController {
	return &bookController{service: bookService}
}

func (b *bookController) FindAll(ctx *gin.Context) {
	books, err := b.service.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, books)
}

func (b *bookController) FindByID(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	book, err := b.service.FindByID(id)
	if err != nil {
		if err == customerrors.ErrNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	ctx.JSON(http.StatusOK, book)
}

func (b *bookController) Create(ctx *gin.Context) {
	book := entity.Book{}
	if err := ctx.ShouldBindJSON(&book); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bookResult, err := b.service.Create(book)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, bookResult)
}

func (b *bookController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	book := entity.Book{}
	if err := ctx.ShouldBindJSON(&book); err != nil { // Use ShouldBindJSON for PUT/PATCH
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedBook, err := b.service.Update(id, book)
	if err != nil {
		if err == customerrors.ErrNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, updatedBook)
}

func (b *bookController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	err = b.service.Delete(id)
	if err != nil {
		if err == customerrors.ErrNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, nil) // 204 No Content for successful deletion
}
