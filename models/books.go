package models

type Book struct {
	ID     uint   `form:"id" json:"id" gorm:"primaryKey,autoIncrement"`
	Title  string `form:"title" json:"title" binding:"required"`
	Author string `form:"author" json:"author" binding:"required"`
}
