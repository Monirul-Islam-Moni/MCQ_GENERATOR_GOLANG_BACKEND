package models

import "time"

type MCQ struct {
	ID           uint `gorm:"primaryKey"`
	Country      string
	Topic        string
	Question     string
	Options      string
	CorrentIndex int
	Difficulty   string
	Language     string
	CreatedAt    time.Time
}
