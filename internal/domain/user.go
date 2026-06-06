package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey"                    json:"id"`
	Name      string         `gorm:"not null;size:100"             json:"name"`
	Email     string         `gorm:"not null;uniqueIndex;size:255" json:"email"`
	Posts     []Post         `gorm:"foreignKey:UserID"             json:"posts,omitempty"`
	CreatedAt time.Time      `                                     json:"created_at"`
	UpdatedAt time.Time      `                                     json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                         json:"-"`
}
