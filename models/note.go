package models

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	Title   string `json:"title"`
	Content string `json:"Content"`
	UserID  uint   `json:"user_id"`
}
