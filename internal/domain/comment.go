package domain

import (
	"time"

	"gorm.io/gorm"
)

// Comment は Post に属し、Author として User (AuthorID) を持つ。
// AuthorID は GORM の命名規則外の FK 名なので foreignKey タグで明示する。
type Comment struct {
	ID        uint           `gorm:"primarykey"          json:"id"`
	PostID    uint           `gorm:"not null;index"      json:"post_id"`
	Post      Post           `gorm:"foreignKey:PostID"   json:"-"`
	AuthorID  uint           `gorm:"not null;index"      json:"author_id"`
	Author    *User          `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Body      string         `gorm:"type:text;not null"  json:"body"`
	CreatedAt time.Time      `                           json:"created_at"`
	UpdatedAt time.Time      `                           json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"               json:"-"`
}
