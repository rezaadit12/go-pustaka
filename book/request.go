package book

import "encoding/json"

type BookRequest struct {
	Title string      `json:"title" binding:"required"`
	Price json.Number `json:"price" binding:"required,number"`
}

type BookRequestUpdate struct {
	Title string      `json:"title"`
	Price json.Number `json:"price"`
}
