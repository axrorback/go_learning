package main

import (
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
)

type Books struct {
	ID      uuid.UUID `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
}

var books []Books

func generateID() uuid.UUID {
	return uuid.New()
}

func BookList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Serverdan Kitoblar Listi Olindi",
		"data": gin.H{
			"books": books,
		},
	})
}

func BookCreate(c *gin.Context) {
	var NewBook Books
	if err := c.ShouldBindJSON(&NewBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Maydonlar to'ldirilmagan",
			"error":   err.Error(),
		})
		return
	}
	ID := generateID()
	NewBook.ID = ID
	books = append(books, NewBook)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Kitob qo'shildi",
		"data": gin.H{
			"book": NewBook,
		},
	})

}

func main() {
	router := gin.Default()
	router.GET("/", BookList)
	router.POST("/books", BookCreate)

	if err := router.Run(":8080"); err != nil {
		panic(err)
	}

}
