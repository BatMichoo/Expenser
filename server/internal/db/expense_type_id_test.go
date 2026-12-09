package database

import (
	"context"
	"expenser/internal/config"
	"expenser/internal/models"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The edit forms pre-select the expense's type, so reads by ID must return it.
func TestGetExpenseByIDReturnsTypeID(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	require.NoError(t, err)
	testDB := InitTestDB(cfg)
	defer testDB.Close()
	ResetTestDB(testDB)

	user := &testUser{DisplayName: "TypeIDTester"}
	require.NoError(t, testDB.AddTestUser(context.Background(), user))

	house := &models.Expense{Section: models.SectionHouse, TypeID: 2, Amount: 10, Date: time.Now(), Metadata: []byte("{}"), CreatedBy: user.ID}
	require.NoError(t, testDB.CreateExpense(context.Background(), house))
	gotHouse, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, house.ID, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, gotHouse.TypeID)

	car := &models.Expense{Section: models.SectionCar, TypeID: 3, Amount: 10, Date: time.Now(), Metadata: []byte("{}"), CreatedBy: user.ID}
	require.NoError(t, testDB.CreateExpense(context.Background(), car))
	gotCar, err := testDB.GetExpenseByID(context.Background(), models.SectionCar, car.ID, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, gotCar.TypeID)
}
