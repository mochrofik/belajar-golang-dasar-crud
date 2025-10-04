package entities

import "time"

type Category struct {
	CategoryId   uint
	CategoryName string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
