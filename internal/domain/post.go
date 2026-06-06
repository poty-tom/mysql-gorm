package domain

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID        uint           `gorm:"primarykey"        json:"id"`
	UserID    uint           `gorm:"not null;index"    json:"user_id"`
	User      User           `gorm:"foreignKey:UserID" json:"-"`
	Title     string         `gorm:"not null;size:200" json:"title"`
	Body      string         `gorm:"type:text"         json:"body"`
	Comments  []Comment      `gorm:"foreignKey:PostID" json:"comments,omitempty"`
	CreatedAt time.Time      `                         json:"created_at"`
	UpdatedAt time.Time      `                         json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"             json:"-"`
}
