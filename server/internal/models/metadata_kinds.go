package models

import (
	"strconv"
	"strings"
	"time"
)

// FormValue reads one field of a submitted form ("" when missing), such as
// (*http.Request).PostFormValue.
type FormValue func(name string) string

// MetadataKind is what one expense type records besides its amount: the
// struct its metadata decodes into, how the form fills it in, and the
// template with its form fields. Every place that depends on an expense
// type's metadata looks it up here, so adding a type is one entry.
type MetadataKind struct {
	Form  string              // template with the extra form fields
	New   func() any          // pointer to an empty metadata struct
	Parse func(FormValue) any // the metadata struct (a value) from the form
}

// HouseMetadata is the metadata of each utility type that records any.
var HouseMetadata = map[int]MetadataKind{
	UtilityElectricity: {
		Form: "house-metadata-electricity",
		New:  func() any { return &ElectricityMetadata{} },
		Parse: func(v FormValue) any {
			return ElectricityMetadata{
				KWhDay:     formFloat(v, "kWhDay"),
				KWhNight:   formFloat(v, "kWhNight"),
				PriceDay:   formFloat(v, "priceDay"),
				PriceNight: formFloat(v, "priceNight"),
			}
		},
	},
	UtilityWater: {
		Form: "house-metadata-water",
		New:  func() any { return &WaterMetadata{} },
		Parse: func(v FormValue) any {
			return WaterMetadata{Quantity: formFloat(v, "quantity"), PricePerUnit: formFloat(v, "pricePerUnit")}
		},
	},
	UtilityGas: {
		Form: "house-metadata-gas",
		New:  func() any { return &GasMetadata{} },
		Parse: func(v FormValue) any {
			return GasMetadata{Quantity: formFloat(v, "quantity"), PricePerUnit: formFloat(v, "pricePerUnit")}
		},
	},
	UtilityInternet: internetTVMetadata,
	UtilityTV:       internetTVMetadata,
	UtilityOther:    otherMetadata("house-metadata-other"),
}

// CarMetadata is the metadata of each car expense type that records any.
var CarMetadata = map[int]MetadataKind{
	CarFuel: {
		Form: "car-metadata-fuel",
		New:  func() any { return &FuelMetadata{} },
		Parse: func(v FormValue) any {
			return FuelMetadata{Liters: formFloat(v, "liters"), PricePerLiter: formFloat(v, "pricePerLiter")}
		},
	},
	CarMaintenance: {
		Form:  "car-metadata-maintenance",
		New:   func() any { return &MaintenanceMetadata{} },
		Parse: parseMaintenance,
	},
	CarInsurance: {
		Form: "car-metadata-insurance",
		New:  func() any { return &InsuranceMetadata{} },
		Parse: func(v FormValue) any {
			validUntil, _ := time.Parse("2006-01-02", v("validUntil"))
			return InsuranceMetadata{Provider: v("provider"), CoverageType: v("coverageType"), ValidUntil: validUntil}
		},
	},
	CarParkingTolls: {
		Form: "car-metadata-parkingtolls",
		New:  func() any { return &ParkingTollsMetadata{} },
		Parse: func(v FormValue) any {
			return ParkingTollsMetadata{Location: v("location"), Duration: v("duration")}
		},
	},
	CarOther: otherMetadata("car-metadata-other"),
}

var internetTVMetadata = MetadataKind{
	Form: "house-metadata-internettv",
	New:  func() any { return &InternetTVMetadata{} },
	Parse: func(v FormValue) any {
		return InternetTVMetadata{Provider: v("provider"), Plan: v("plan")}
	},
}

func otherMetadata(form string) MetadataKind {
	return MetadataKind{
		Form:  form,
		New:   func() any { return &OtherMetadata{} },
		Parse: func(v FormValue) any { return OtherMetadata{CustomName: v("customName")} },
	}
}

// parseMaintenance reads the part picked from the list and any others
// typed in, comma-separated.
func parseMaintenance(v FormValue) any {
	var parts []string
	if p := v("parts"); p != "" {
		parts = append(parts, p)
	}
	for _, p := range strings.Split(v("otherParts"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return MaintenanceMetadata{Parts: parts, LaborCost: formFloat(v, "laborCost")}
}

// formFloat is the field as a number, 0 when missing or invalid.
func formFloat(v FormValue, name string) float64 {
	f, _ := strconv.ParseFloat(v(name), 64)
	return f
}
