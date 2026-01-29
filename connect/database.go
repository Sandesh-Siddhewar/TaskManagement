package connect

import (
	"fmt"
	"log"

	"github.com/Sandesh-Siddhewar/TaskManagement/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDataBase() {

	dsn := "root:Admin@1234@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	// Database connection logic here
	if err != nil {
		log.Fatal("Failed to connect to database!")
	}
	var p *int
	fmt.Println(*p) // Panic: invalid memory address or nil pointer dereference

	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal("Failed to get database instance!")
	}

	err = sqlDB.Ping()
	if err != nil {

		log.Fatal("Failed to ping database!")
	}

	log.Println("Database connection established")
	//database.AutoMigrate(&models.Book{})

	err = database.AutoMigrate(&models.Book{})
	if err != nil {
		log.Fatal("Failed to migrate database schema!")
	}
	log.Println("Database migrated successfully")

	DB = database

}
