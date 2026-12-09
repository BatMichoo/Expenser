package database

import (
	"context"
	"fmt"

	"expenser/internal/models"
)

// expenseTable is where a section's typed expenses are stored. The names
// are fixed identifiers, never user input, so they are safe to put into
// SQL text.
type expenseTable struct {
	Table       string
	TypeColumn  string
	TypeTable   string
	DateColumn  string
	OwnerColumn string
}

// expenseTableFor returns the house or car expense table.
func expenseTableFor(s models.Section) (expenseTable, error) {
	switch s {
	case models.SectionHouse:
		return expenseTable{Table: "home_expenses", TypeColumn: "utility_type_id", TypeTable: "utility_types", DateColumn: "expense_date", OwnerColumn: "created_by"}, nil
	case models.SectionCar:
		return expenseTable{Table: "car_expenses", TypeColumn: "car_expense_type_id", TypeTable: "car_expense_types", DateColumn: "expense_date", OwnerColumn: "created_by"}, nil
	}
	return expenseTable{}, fmt.Errorf("section %q: %w", s, models.ErrInvalidCategory)
}

// GetSectionTypes lists the expense types of the house or car section in
// ID order.
func (db *DB) GetSectionTypes(ctx context.Context, s models.Section) ([]models.TypeOption, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	types, err := queryAll(ctx, db.conn, func(r rowScanner, o *models.TypeOption) error {
		return r.Scan(&o.ID, &o.Name)
	}, `SELECT id, name FROM `+t.TypeTable+` ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s types: %w", s, err)
	}
	return types, nil
}
