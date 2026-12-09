package models

// ElectricityMetadata represents detailed info for electricity bills
type ElectricityMetadata struct {
	KWhDay     float64 `json:"kWh_day"`
	KWhNight   float64 `json:"kWh_night"`
	PriceDay   float64 `json:"price_day"`
	PriceNight float64 `json:"price_night"`
}

// GasMetadata represents detailed info for gas bills
type GasMetadata struct {
	Quantity     float64 `json:"quantity"`
	PricePerUnit float64 `json:"price_per_unit"`
}

// WaterMetadata represents detailed info for water bills
type WaterMetadata struct {
	Quantity     float64 `json:"quantity"` // in m3
	PricePerUnit float64 `json:"price_per_unit"`
}

// InternetTVMetadata represents info for internet or TV bills
type InternetTVMetadata struct {
	Provider string `json:"provider"`
	Plan     string `json:"plan"`
}
