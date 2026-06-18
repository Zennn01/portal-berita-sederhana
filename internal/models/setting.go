package models

import "time"

type Setting struct {
	ID           uint   `gorm:"primaryKey"`
	SettingKey   string `gorm:"size:120;uniqueIndex;not null"`
	SettingValue string `gorm:"type:text"`
	UpdatedAt    time.Time
}
