package models

type Menu struct {
	ID			uint 	`gorm:"primaryKey"`
	Name		string
	Description string
	Price		float64
}