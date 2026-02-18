package entity

type Book struct {
	ID          int64  `json:"id"`
	Title       string `json:"title" binding:"required"`
	Author      string `json:"author" binding:"required"`
	Description string `json:"description"`
}
