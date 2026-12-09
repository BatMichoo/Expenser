package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"expenser/internal/models"

	"github.com/google/uuid"
)

// House and car expenses are stored alike, each section in its own tables
// (see expenseTableFor), so one set of queries serves both.

// expenseColumns selects an expense joined to its type, in scanExpense's
// order. The table is aliased e and its type table ty.
func expenseColumns(t expenseTable) string {
	return fmt.Sprintf(`
		SELECT e.id, e.%[1]s, ty.name, e.amount, e.discount_amount, e.%[2]s, e.notes, e.metadata, e.created_at, e.%[3]s
		FROM %[4]s e
		JOIN %[5]s ty ON ty.id = e.%[1]s`,
		t.TypeColumn, t.DateColumn, t.OwnerColumn, t.Table, t.TypeTable)
}

func scanExpense(r rowScanner, e *models.Expense) error {
	return r.Scan(&e.ID, &e.TypeID, &e.Type, &e.Amount, &e.DiscountAmount,
		&e.Date, &e.Notes, &e.Metadata, &e.CreatedAt, &e.CreatedBy)
}

// GetExpenseByID returns the user's house or car expense with the given ID,
// or nil when no such expense belongs to the user.
func (db *DB) GetExpenseByID(ctx context.Context, s models.Section, id int, userID uuid.UUID) (*models.Expense, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	e := models.Expense{Section: s}
	err = scanExpense(db.conn.QueryRowContext(ctx,
		expenseColumns(t)+` WHERE e.id = $1 AND e.`+t.OwnerColumn+` = $2`, id, userID), &e)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get %s expense: %w", s, err)
	}
	return &e, nil
}

// GetExpensesForMonth returns the user's house or car expenses dated in
// the month, newest first.
func (db *DB) GetExpensesForMonth(ctx context.Context, s models.Section, month time.Month, year int, userID uuid.UUID) ([]models.Expense, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	from, to := monthRange(month, year)
	expenses, err := queryAll(ctx, db.conn, func(r rowScanner, e *models.Expense) error {
		e.Section = s
		return scanExpense(r, e)
	}, expenseColumns(t)+fmt.Sprintf(`
		WHERE e.%[1]s = $1 AND e.%[2]s >= $2 AND e.%[2]s < $3
		ORDER BY e.%[2]s DESC, e.id DESC`, t.OwnerColumn, t.DateColumn), userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s expenses: %w", s, err)
	}
	return expenses, nil
}

// CreateExpense stores a house or car expense (by its Section) and fills
// in its ID, creation time, type name and the amounts as stored (rounded
// to the cent).
func (db *DB) CreateExpense(ctx context.Context, e *models.Expense) error {
	t, err := expenseTableFor(e.Section)
	if err != nil {
		return err
	}
	query := fmt.Sprintf(`
		INSERT INTO %[1]s (%[2]s, amount, discount_amount, %[3]s, notes, metadata, %[4]s)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, (SELECT name FROM %[5]s WHERE id = %[2]s), amount::float8, discount_amount::float8`,
		t.Table, t.TypeColumn, t.DateColumn, t.OwnerColumn, t.TypeTable)
	err = db.conn.QueryRowContext(ctx, query,
		e.TypeID, e.Amount, e.DiscountAmount, e.Date, e.Notes, e.Metadata, e.CreatedBy,
	).Scan(&e.ID, &e.CreatedAt, &e.Type, &e.Amount, &e.DiscountAmount)
	if err != nil {
		return fmt.Errorf("failed to create %s expense: %w", e.Section, err)
	}
	return nil
}

// EditExpense updates the user's house or car expense (by its Section and
// ID) and fills in its type name and the amounts as stored. It returns an
// error wrapping sql.ErrNoRows when no such expense belongs to the user.
func (db *DB) EditExpense(ctx context.Context, e *models.Expense, userID uuid.UUID) error {
	t, err := expenseTableFor(e.Section)
	if err != nil {
		return err
	}
	query := fmt.Sprintf(`
		UPDATE %[1]s
		SET %[2]s = $2, amount = $3, discount_amount = $4, %[3]s = $5, notes = $6, metadata = $7
		WHERE id = $1 AND %[4]s = $8
		RETURNING (SELECT name FROM %[5]s WHERE id = $2), amount::float8, discount_amount::float8`,
		t.Table, t.TypeColumn, t.DateColumn, t.OwnerColumn, t.TypeTable)
	err = db.conn.QueryRowContext(ctx, query,
		e.ID, e.TypeID, e.Amount, e.DiscountAmount, e.Date, e.Notes, e.Metadata, userID,
	).Scan(&e.Type, &e.Amount, &e.DiscountAmount)
	if err != nil {
		return fmt.Errorf("error editing %s expense: %w", e.Section, err)
	}
	return nil
}

// DeleteExpense deletes the user's house or car expense. It returns false
// when no such expense belongs to the user.
func (db *DB) DeleteExpense(ctx context.Context, s models.Section, id int, userID uuid.UUID) (bool, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return false, err
	}
	res, err := db.conn.ExecContext(ctx,
		`DELETE FROM `+t.Table+` WHERE id = $1 AND `+t.OwnerColumn+` = $2`, id, userID)
	if err != nil {
		return false, fmt.Errorf("error deleting %s expense: %w", s, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("error deleting %s expense: %w", s, err)
	}
	return n > 0, nil
}

// GetExpenseMonthlyTotals returns net house or car spending (amount minus
// discount) per month, keyed "YYYY-MM", for expenses dated in [from, to).
func (db *DB) GetExpenseMonthlyTotals(ctx context.Context, s models.Section, userID uuid.UUID, from, to time.Time) (map[string]float64, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	return db.monthlyTotals(ctx, fmt.Sprintf(`
		SELECT to_char(%[2]s, 'YYYY-MM'), SUM(amount - discount_amount)
		FROM %[1]s
		WHERE %[3]s = $1 AND %[2]s >= $2 AND %[2]s < $3
		GROUP BY 1`, t.Table, t.DateColumn, t.OwnerColumn), userID, from, to)
}

// GetExpenseTypeTotals returns net house or car spending per expense type,
// keyed by name, for [from, to).
func (db *DB) GetExpenseTypeTotals(ctx context.Context, s models.Section, userID uuid.UUID, from, to time.Time) (map[string]float64, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	return db.monthlyTotals(ctx, fmt.Sprintf(`
		SELECT ty.name, SUM(e.amount - e.discount_amount)
		FROM %[1]s e
		JOIN %[2]s ty ON ty.id = e.%[3]s
		WHERE e.%[4]s = $1 AND e.%[5]s >= $2 AND e.%[5]s < $3
		GROUP BY ty.name`, t.Table, t.TypeTable, t.TypeColumn, t.OwnerColumn, t.DateColumn), userID, from, to)
}

// GetExpenseSpendHistory returns net house or car spending per expense type
// and day for [from, to).
func (db *DB) GetExpenseSpendHistory(ctx context.Context, s models.Section, userID uuid.UUID, from, to time.Time) ([]models.SpendEntry, error) {
	t, err := expenseTableFor(s)
	if err != nil {
		return nil, err
	}
	return db.spendHistory(ctx, fmt.Sprintf(`
		SELECT ty.name, to_char(e.%[5]s, 'YYYY-MM-DD'), SUM(e.amount - e.discount_amount)
		FROM %[1]s e
		JOIN %[2]s ty ON ty.id = e.%[3]s
		WHERE e.%[4]s = $1 AND e.%[5]s >= $2 AND e.%[5]s < $3
		GROUP BY 1, 2`, t.Table, t.TypeTable, t.TypeColumn, t.OwnerColumn, t.DateColumn), userID, from, to)
}
