package models

import (
	"time"

	"github.com/google/uuid"
)

// Expense is a house or car expense: an amount spent on one of its
// section's types (a utility or a car expense type), with the metadata
// that type records (see HouseMetadata and CarMetadata).
type Expense struct {
	ID             int
	Section        Section
	TypeID         int
	Type           string // the type's name
	Amount         float64
	DiscountAmount float64
	Date           time.Time
	Notes          string
	Metadata       Metadata
	CreatedAt      time.Time
	CreatedBy      uuid.UUID
}

// UnmarshalMetadata returns the metadata struct for the expense's type, or
// nil when it has none.
func (e Expense) UnmarshalMetadata() any {
	return decodeMetadata(e.Metadata, newMetadata(MetadataKinds(e.Section), e.TypeID))
}

// MetadataKinds is the metadata registry of the house or car section, nil
// for any other.
func MetadataKinds(s Section) map[int]MetadataKind {
	switch s {
	case SectionHouse:
		return HouseMetadata
	case SectionCar:
		return CarMetadata
	}
	return nil
}

// ExpenseResponse is what the expense row and success modal are rendered
// from after an expense is saved or deleted.
type ExpenseResponse struct {
	Expense *Expense // nil after a delete
	Modal   *ModalContent
	Lang    string
}

// EditExpenseFormData fills in the edit form of a house or car expense.
type EditExpenseFormData struct {
	Expense  *Expense
	Types    []TypeOption
	Metadata any
	Lang     string
}
