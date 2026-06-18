package models

import "time"

type Banner struct {
	ID        uint   `gorm:"primaryKey"`
	Title     string `gorm:"size:160;not null"`
	Image     string `gorm:"size:255"`
	Link      string `gorm:"size:255"`
	Position  string `gorm:"size:60;index"`
	IsActive  bool   `gorm:"default:true"`
	StartDate *time.Time
	EndDate   *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
