package business

import (
	"time"

	"uuid"
)

type Business struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Address   Address   `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}
type Address struct {
	City            string `json:"city"`
	Street          string `json:"street"`
	BuildingNumber  string `json:"building_number"`
	ApartmentNumber string `json:"apartment_number"`
	Comment         string `json:"comment"`
}
