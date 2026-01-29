package main

import (
	"github.com/Sandesh-Siddhewar/TaskManagement/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	routes.RegisterBookRoutes(r)
	r.Run(":8081")
}
