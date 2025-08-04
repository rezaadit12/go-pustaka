package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"go_pustaka_api/book"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service book.Service
}

func NewHandler(service book.Service) *Handler {
	return &Handler{service}
}

func convertToBookResponse(b book.Book) book.BookResponse {
	return book.BookResponse{
		ID:    b.ID,
		Title: b.Title,
		Price: b.Price,
	}
}

func (h *Handler) GetAllBooks(c *gin.Context) {
	dataBook, err := h.service.ServiceFindAll()
	if err != nil {
		panic(err)
	}

	var booksResponse []book.BookResponse

	for _, b := range dataBook {
		bookResponse := convertToBookResponse(b)

		booksResponse = append(booksResponse, bookResponse)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "get books sucessfully",
		"total":   len(dataBook),
		"data":    booksResponse,
	})
}

func (h *Handler) GetBookByID(c *gin.Context) {
	paramId := c.Param("id")
	id, _ := strconv.Atoi(paramId)

	b, err := h.service.ServiceFindById(id)
	if err != nil {
		panic(err)
	}

	bookResponse := convertToBookResponse(b)

	c.JSON(http.StatusOK, gin.H{
		"message": "get book by id successfully",
		"data":    bookResponse,
	})
}

func (h *Handler) StoreBookHandler(c *gin.Context) {
	var bookRequest book.BookRequest

	err := c.ShouldBindJSON(&bookRequest)
	if err != nil {

		errorMessages := []string{}
		for _, e := range err.(validator.ValidationErrors) {
			errorMessage := fmt.Sprintf("Error on field %s, condition %s", e.Field(), e.ActualTag())
			errorMessages = append(errorMessages, errorMessage)
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"errors": errorMessages,
		})
		return
	}

	dataBook, err := h.service.ServiceCreate(bookRequest)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": err,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": dataBook,
	})
}

func (h *Handler) UpdateBook(c *gin.Context) {
	var bookRequest book.BookRequestUpdate
	paramId := c.Param("id")
	id, _ := strconv.Atoi(paramId)

	err := c.ShouldBindJSON(&bookRequest)
	if err != nil {
		panic(err)
	}

	updateBook, err := h.service.ServiceUpdate(id, bookRequest)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "update book successfully",
		"data":    updateBook,
	})
}

func (h *Handler) DeleteBook(c *gin.Context) {
	paramId := c.Param("id")
	id, err := strconv.Atoi(paramId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid book id",
		})
		return
	}

	deleteBook, err := h.service.ServiceDelete(id)
	if err != nil {
		// Tangani error jika data tidak ditemukan
		if err.Error() == "data buku tidak ditemukan" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Tangani error lainnya
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "gagal menghapus buku",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "book deleted successfully",
		"data":    deleteBook,
	})
}
