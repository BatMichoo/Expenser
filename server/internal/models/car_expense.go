package models

import (
	"time"
)

// FuelMetadata represents detailed info for fuel purchases
type FuelMetadata struct {
	Liters        float64 `json:"liters"`
	PricePerLiter float64 `json:"price_per_liter"`
}

// MaintenanceMetadata represents detailed info for car repairs/maintenance
type MaintenanceMetadata struct {
	Parts     []string `json:"parts"`
	LaborCost float64  `json:"labor_cost"`
}

// InsuranceMetadata represents info for car insurance
type InsuranceMetadata struct {
	Provider     string    `json:"provider"`
	CoverageType string    `json:"coverage_type"`
	ValidUntil   time.Time `json:"valid_until"`
}

// ParkingTollsMetadata represents info for parking or tolls
type ParkingTollsMetadata struct {
	Location string `json:"location"`
	Duration string `json:"duration"` // e.g. "2 hours"
}
