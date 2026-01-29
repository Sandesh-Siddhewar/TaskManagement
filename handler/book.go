package handler

import (
	"net/http"

	"github.com/Sandesh-Siddhewar/TaskManagement/connect"
	"github.com/Sandesh-Siddhewar/TaskManagement/models"
	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	var books []models.Book
	if err := connect.DB.Find(&books).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to retrieve books"})
		return
	}
	c.JSON(http.StatusOK, books)
}

func CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := connect.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create book"})
		return
	}
	c.JSON(http.StatusOK, book)
}
func DeleteBook(c *gin.Context) {
	var book models.Book
	id := c.Param("id")
	if err := connect.DB.Delete(&book, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to delete book"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
}

func UpdateBook(c *gin.Context) {
	var book models.Book
	id := c.Param("id")
	if err := connect.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book not found"})
		return
	}
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := connect.DB.Save(&book).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update book"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func GetBookByID(c *gin.Context) {
	var book models.Book
	id := c.Param("id")
	if err := connect.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func UpdateBookTitle(c *gin.Context) {
	var book models.Book
	id := c.Param("id")
	if err := connect.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book not found"})
		return
	}
	var input struct {
		Title  string `json:"title" binding:"required"`
		Author string `json:"author" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book.Title = input.Title
	book.Author = input.Author
	if err := connect.DB.Save(&book).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update book"})
		return
	}
	c.JSON(http.StatusOK, book)
}
