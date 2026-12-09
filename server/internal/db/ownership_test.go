package database

import (
	"context"
	"database/sql"
	"expenser/internal/config"
	"expenser/internal/models"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExpenseOwnership checks that get, edit and delete by ID only reach the
// owner's expenses.
func TestExpenseOwnership(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	require.NoError(t, err)

	testDB := InitTestDB(cfg)
	defer testDB.Close()
	ResetTestDB(testDB)

	owner := &testUser{DisplayName: "owner"}
	other := &testUser{DisplayName: "other"}
	require.NoError(t, testDB.AddTestUser(context.Background(), owner))
	require.NoError(t, testDB.AddTestUser(context.Background(), other))

	t.Run("Car", func(t *testing.T) {
		exp := &models.Expense{Section: models.SectionCar, TypeID: 1, Amount: 10, Date: time.Now(), CreatedBy: owner.ID}
		require.NoError(t, testDB.CreateExpense(context.Background(), exp))

		got, err := testDB.GetExpenseByID(context.Background(), models.SectionCar, exp.ID, other.ID)
		assert.NoError(t, err)
		assert.Nil(t, got)

		exp.Amount = 99
		assert.ErrorIs(t, testDB.EditExpense(context.Background(), exp, other.ID), sql.ErrNoRows)

		deleted, err := testDB.DeleteExpense(context.Background(), models.SectionCar, exp.ID, other.ID)
		assert.NoError(t, err)
		assert.False(t, deleted)

		got, err = testDB.GetExpenseByID(context.Background(), models.SectionCar, exp.ID, owner.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, 10.0, got.Amount)
	})

	t.Run("House", func(t *testing.T) {
		exp := &models.Expense{Section: models.SectionHouse, TypeID: 1, Amount: 10, Date: time.Now(), CreatedBy: owner.ID}
		require.NoError(t, testDB.CreateExpense(context.Background(), exp))

		got, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, exp.ID, other.ID)
		assert.NoError(t, err)
		assert.Nil(t, got)

		exp.Amount = 99
		assert.ErrorIs(t, testDB.EditExpense(context.Background(), exp, other.ID), sql.ErrNoRows)

		deleted, err := testDB.DeleteExpense(context.Background(), models.SectionHouse, exp.ID, other.ID)
		assert.NoError(t, err)
		assert.False(t, deleted)

		got, err = testDB.GetExpenseByID(context.Background(), models.SectionHouse, exp.ID, owner.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, 10.0, got.Amount)
	})

	t.Run("Groceries", func(t *testing.T) {
		exp := &models.GroceriesExpense{UserID: owner.ID, CategoryID: 7, Product: "Milk", Quantity: 1, PurchaseDate: time.Now()}
		require.NoError(t, testDB.CreateGroceriesExpense(context.Background(), exp))

		_, err := testDB.GetGroceriesExpenseByID(context.Background(), exp.ID, other.ID)
		assert.ErrorIs(t, err, sql.ErrNoRows)

		exp.Product = "Changed"
		assert.ErrorIs(t, testDB.EditGroceriesExpense(context.Background(), exp, other.ID), sql.ErrNoRows)

		deleted, err := testDB.DeleteGroceriesExpense(context.Background(), exp.ID, other.ID)
		assert.NoError(t, err)
		assert.False(t, deleted)

		got, err := testDB.GetGroceriesExpenseByID(context.Background(), exp.ID, owner.ID)
		require.NoError(t, err)
		assert.Equal(t, "Milk", got.Product)
	})
}

// TestExpenseWithoutMetadata checks that expense types without metadata are
// stored as NULL and read back as empty.
func TestExpenseWithoutMetadata(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	require.NoError(t, err)

	testDB := InitTestDB(cfg)
	defer testDB.Close()
	ResetTestDB(testDB)

	user := &testUser{DisplayName: "nometa"}
	require.NoError(t, testDB.AddTestUser(context.Background(), user))

	car := &models.Expense{Section: models.SectionCar, TypeID: 4, Amount: 8, Date: time.Now(), CreatedBy: user.ID}
	require.NoError(t, testDB.CreateExpense(context.Background(), car))
	gotCar, err := testDB.GetExpenseByID(context.Background(), models.SectionCar, car.ID, user.ID)
	require.NoError(t, err)
	require.NotNil(t, gotCar)
	assert.Empty(t, gotCar.Metadata)

	cars, err := testDB.GetExpensesForMonth(context.Background(), models.SectionCar, car.Date.Month(), car.Date.Year(), user.ID)
	require.NoError(t, err)
	assert.Len(t, cars, 1)

	house := &models.Expense{Section: models.SectionHouse, TypeID: 6, Amount: 20, Date: time.Now(), CreatedBy: user.ID}
	require.NoError(t, testDB.CreateExpense(context.Background(), house))
	gotHouse, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, house.ID, user.ID)
	require.NoError(t, err)
	require.NotNil(t, gotHouse)
	assert.Empty(t, gotHouse.Metadata)
}
