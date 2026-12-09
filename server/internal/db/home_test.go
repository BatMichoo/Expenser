package database

import (
	"context"
	"expenser/internal/config"
	"expenser/internal/models"
	"log"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateHomeExpense(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Panicf("Couldn't load config in test Create Home Expense %v", err)
		t.FailNow()
	}

	testDB := InitTestDB(cfg)
	defer testDB.Close()

	type testCase struct {
		name     string
		input    *models.Expense
		setup    func(t *testing.T) uuid.UUID
		wantErr  bool
		validate func(t *testing.T, got *models.Expense)
	}

	expenseDate := time.Now()
	tests := []testCase{
		{
			name: "Valid",
			setup: func(t *testing.T) uuid.UUID {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				return TestUserRegisterModel.ID
			},
			input: &models.Expense{Section: models.SectionHouse,
				Amount:         250.00,
				DiscountAmount: 25.00,
				Date:           expenseDate,
				TypeID:         3,
				Notes:          "Test 1234",
				Metadata:       []byte("{}"),
			},
			wantErr: false,
			validate: func(t *testing.T, got *models.Expense) {
				assert.Equal(t, 250.00, got.Amount)
				assert.Equal(t, 25.00, got.DiscountAmount)
				assert.Equal(t, expenseDate.Local().Round(time.Second), got.Date.Local().Round(time.Second))
				assert.Equal(t, "Gas", got.Type)
				assert.Equal(t, "Test 1234", got.Notes)
			},
		},
		{
			name: "Invalid utility type",
			setup: func(t *testing.T) uuid.UUID {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				return TestUserRegisterModel.ID
			},
			input: &models.Expense{Section: models.SectionHouse,
				Amount:   250.00,
				Date:     expenseDate,
				TypeID:   0,
				Notes:    "Test 1234",
				Metadata: []byte("{}"),
			},
			wantErr: true,
			validate: func(t *testing.T, got *models.Expense) {
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetTestDB(testDB)

			userId := tt.setup(t)
			tt.input.CreatedBy = userId

			err := testDB.CreateExpense(context.Background(), tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)

			got, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, tt.input.ID, TestUserRegisterModel.ID)
			assert.NoError(t, err)
			assert.NotNil(t, got)
			tt.validate(t, got)
		})
	}
}

func TestEditHomeExpense(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Panicf("Couldn't load config in test Edit Home Expense %v", err)
		t.FailNow()
	}

	testDB := InitTestDB(cfg)
	defer testDB.Close()

	type testCase struct {
		name     string
		input    *models.Expense
		setup    func(t *testing.T) int
		wantErr  bool
		validate func(t *testing.T, got *models.Expense)
	}

	expenseDate := time.Now()
	tests := []testCase{
		{
			name: "Valid",
			setup: func(t *testing.T) int {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				initial := &models.Expense{Section: models.SectionHouse,
					Amount:    150.00,
					Date:      expenseDate.Add(time.Hour * 24),
					TypeID:    1,
					Notes:     "Test 1234567",
					CreatedBy: TestUserRegisterModel.ID,
					Metadata:  []byte("{}"),
				}

				err := testDB.CreateExpense(context.Background(), initial)
				if err != nil {
					t.Skipf("Error setting up existing expense test: %v", err)
				}

				return initial.ID
			},
			input: &models.Expense{Section: models.SectionHouse,
				Amount:         250.00,
				DiscountAmount: 50.00,
				Date:           expenseDate,
				TypeID:         3,
				Notes:          "Test 1234",
				Metadata:       []byte("{}"),
			},
			wantErr: false,
			validate: func(t *testing.T, got *models.Expense) {
				assert.Equal(t, 250.00, got.Amount)
				assert.Equal(t, 50.00, got.DiscountAmount)
				assert.Equal(t, expenseDate.Local().Round(time.Second), got.Date.Local().Round(time.Second))
				assert.Equal(t, "Gas", got.Type)
				assert.Equal(t, "Test 1234", got.Notes)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetTestDB(testDB)

			tt.input.ID = tt.setup(t)

			err := testDB.EditExpense(context.Background(), tt.input, TestUserRegisterModel.ID)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)

			got, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, tt.input.ID, TestUserRegisterModel.ID)
			assert.NoError(t, err)
			assert.NotNil(t, got)
			tt.validate(t, got)
		})
	}
}

func TestGetHomeExpense(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Panicf("Couldn't load config in test Get Home Expense %v", err)
		t.FailNow()
	}

	testDB := InitTestDB(cfg)
	defer testDB.Close()

	type testCase struct {
		name     string
		input    any
		setup    func(t *testing.T) int
		wantErr  bool
		wantNil  bool
		validate func(t *testing.T, got *models.Expense)
	}

	expenseDate := time.Now()
	tests := []testCase{
		{
			name: "Existing Expense",
			setup: func(t *testing.T) int {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				expense := &models.Expense{Section: models.SectionHouse,
					Amount:         250.00,
					DiscountAmount: 10.00,
					Date:           expenseDate,
					TypeID:         3,
					Notes:          "Test 1234",
					CreatedBy:      TestUserRegisterModel.ID,
					Metadata:       []byte("{}"),
				}

				err := testDB.CreateExpense(context.Background(), expense)
				if err != nil {
					t.Skipf("Error setting up existing expense test: %v", err)
				}

				return expense.ID
			},
			input:   0,
			wantErr: false,
			wantNil: false,
			validate: func(t *testing.T, got *models.Expense) {
				assert.Equal(t, 250.00, got.Amount)
				assert.Equal(t, 10.00, got.DiscountAmount)
				assert.Equal(t, expenseDate.Local().Round(time.Second), got.Date.Local().Round(time.Second))
				assert.Equal(t, "Gas", got.Type)
				assert.Equal(t, "Test 1234", got.Notes)
			},
		},
		{
			name: "Missing expense",
			setup: func(t *testing.T) int {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				expense := &models.Expense{Section: models.SectionHouse,
					Amount:    250.00,
					Date:      expenseDate,
					TypeID:    3,
					Notes:     "Test 1234",
					CreatedBy: TestUserRegisterModel.ID,
					Metadata:  []byte("{}"),
				}

				err := testDB.CreateExpense(context.Background(), expense)
				if err != nil {
					t.Skipf("Error setting up missing expense test: %v", err)
				}

				return expense.ID + 1
			},
			input: &models.Expense{Section: models.SectionHouse,
				Amount:   250.00,
				Date:     expenseDate,
				TypeID:   0,
				Notes:    "Test 1234",
				Metadata: []byte("{}"),
			},
			wantErr: false,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetTestDB(testDB)

			ID := tt.setup(t)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)

			got, err := testDB.GetExpenseByID(context.Background(), models.SectionHouse, ID, TestUserRegisterModel.ID)
			assert.NoError(t, err)

			if tt.wantNil {
				assert.Nil(t, got)
				return
			}

			assert.NotNil(t, got)
			tt.validate(t, got)
		})
	}
}

func TestGetMultipleHomeExpenses(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Panicf("Couldn't load config in test Get Multiple Home Expense %v", err)
		t.FailNow()
	}

	testDB := InitTestDB(cfg)
	defer testDB.Close()

	type testCase struct {
		name       string
		funcToTest func(userId uuid.UUID) ([]models.Expense, error)
		expected   []models.Expense
		setup      func(t *testing.T)
		wantErr    bool
		validate   func(t *testing.T, exp []models.Expense, got []models.Expense)
	}

	expenseDate := time.Now()
	tests := []testCase{
		{
			name: "Expenses for month",
			funcToTest: func(userId uuid.UUID) ([]models.Expense, error) {
				return testDB.GetExpensesForMonth(context.Background(), models.SectionHouse, expenseDate.Month(), expenseDate.Year(), userId)
			},
			setup: func(t *testing.T) {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				expenses := []models.Expense{
					{
						Section:   models.SectionHouse,
						Amount:    250.00,
						Date:      expenseDate.Add(time.Duration(31 * 24 * time.Hour)),
						TypeID:    3,
						Notes:     "Test 1234",
						CreatedBy: TestUserRegisterModel.ID,
						Metadata:  []byte("{}"),
					},
					{
						Section:   models.SectionHouse,
						Amount:    350.00,
						Date:      expenseDate,
						TypeID:    2,
						Notes:     "Test 12345",
						CreatedBy: TestUserRegisterModel.ID,
						Metadata:  []byte("{}"),
					},
					{
						Section:   models.SectionHouse,
						Amount:    450.00,
						Date:      expenseDate,
						TypeID:    5,
						Notes:     "Test 123456",
						CreatedBy: TestUserRegisterModel.ID,
						Metadata:  []byte("{}"),
					},
				}

				for _, exp := range expenses {
					err := testDB.CreateExpense(context.Background(), &exp)
					if err != nil {
						t.Skipf("Error setting up existing expense test: %v", err)
					}
				}
			},
			// Same date: the one added last comes first.
			expected: []models.Expense{
				{
					Section:  models.SectionHouse,
					Amount:   450.00,
					Date:     expenseDate.Add(time.Duration(30 * 24 * time.Hour)),
					Type:     "TV",
					Notes:    "Test 123456",
					Metadata: []byte("{}"),
				},
				{
					Section:  models.SectionHouse,
					Amount:   350.00,
					Date:     expenseDate.Add(time.Duration(30 * 24 * time.Hour)),
					Type:     "Water",
					Notes:    "Test 12345",
					Metadata: []byte("{}"),
				},
			},
			wantErr: false,
			validate: func(t *testing.T, exp []models.Expense, got []models.Expense) {
				actual := got
				for i, act := range actual {
					assert.Equal(t, exp[i].Amount, act.Amount)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetTestDB(testDB)

			tt.setup(t)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)

			got, err := tt.funcToTest(TestUserRegisterModel.ID)
			assert.NoError(t, err)

			assert.NotNil(t, got)
			tt.validate(t, tt.expected, got)
		})
	}
}

func TestDeleteHomeExpense(t *testing.T) {
	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Panicf("Couldn't load config in test Delete Home Expense %v", err)
		t.FailNow()
	}

	testDB := InitTestDB(cfg)
	defer testDB.Close()

	type testCase struct {
		name     string
		input    *models.Expense
		setup    func(t *testing.T, he *models.Expense)
		wantErr  bool
		validate func(t *testing.T, got bool)
	}

	expenseDate := time.Now()
	tests := []testCase{
		{
			name: "Has existing expense",
			input: &models.Expense{Section: models.SectionHouse,
				Amount:   250.00,
				Date:     expenseDate,
				TypeID:   3,
				Notes:    "Test 1234",
				Metadata: []byte("{}"),
			},
			setup: func(t *testing.T, he *models.Expense) {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				he.CreatedBy = TestUserRegisterModel.ID
				err := testDB.CreateExpense(context.Background(), he)
				if err != nil {
					t.Skipf("Error setting up deleting existing expense test: %v", err)
				}
			},
			wantErr: false,
			validate: func(t *testing.T, got bool) {
				assert.True(t, got)
			},
		},
		{
			name: "No existing expense",
			setup: func(t *testing.T, he *models.Expense) {
				testDB.AddTestUser(context.Background(), TestUserRegisterModel)
				he.CreatedBy = TestUserRegisterModel.ID
				he.ID = 15000
			},
			input: &models.Expense{Section: models.SectionHouse,
				Amount:   250.00,
				Date:     expenseDate,
				TypeID:   0,
				Notes:    "Test 1234",
				Metadata: []byte("{}"),
			},
			wantErr: false,
			validate: func(t *testing.T, got bool) {
				assert.False(t, got)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetTestDB(testDB)
			tt.setup(t, tt.input)

			got, err := testDB.DeleteExpense(context.Background(), models.SectionHouse, tt.input.ID, TestUserRegisterModel.ID)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, got)

			tt.validate(t, got)
		})
	}
}
