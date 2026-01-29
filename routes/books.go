package routes

import (
	"github.com/Sandesh-Siddhewar/TaskManagement/handler"
	"github.com/gin-gonic/gin"
)

func RegisterBookRoutes(router *gin.Engine) {

	routers := router.Group("books/")
	// Route registration logic here
	routers.GET("", handler.GetBooks)
	routers.POST("", handler.CreateBook)
	routers.DELETE("/:id", handler.DeleteBook)
	routers.PUT("/:id", handler.UpdateBook)
	routers.GET("/:id", handler.GetBookByID)
	routers.PATCH("/:id/title", handler.UpdateBookTitle)
}
