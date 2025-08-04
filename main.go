package main

import (
	"fmt"
	"go_pustaka_api/book"
	"go_pustaka_api/handler"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {

	dsn := "root:@tcp(127.0.0.1:3306)/pustaka_api?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	fmt.Println("database connnect")

	db.AutoMigrate(&book.Book{})

	bookRepository := book.NewRepository(db)
	bookService := book.NewService(bookRepository)
	bookHandler := handler.NewHandler(bookService)
	r := gin.Default()

	v1 := r.Group("/v1")
	v1.GET("/books", bookHandler.GetAllBooks)
	v1.GET("/books/:id", bookHandler.GetBookByID)
	v1.PUT("/books/:id", bookHandler.UpdateBook)
	v1.DELETE("/books/:id", bookHandler.DeleteBook)

	v1.POST("/books", bookHandler.StoreBookHandler)
	r.Run()
}
