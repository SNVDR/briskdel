package business

import (
	"time"

	"uuid"
)

type Business struct {
	ID        uuid.UUID
	Name      string
	Address   Address
	CreatedAt time.Time
}
type Address struct {
	City            string
	Street          string
	BuildingNumber  string
	ApartmentNumber string
	Comment         string
}
