package models

import "time"

// Media describes a file that can be shared across posts.
type Media struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	URL       string    `gorm:"size:255;not null" json:"url" binding:"required,max=255"`
	Type      string    `gorm:"size:50;not null" json:"type" binding:"required,max=50"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
