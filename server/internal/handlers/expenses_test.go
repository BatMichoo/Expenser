package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"expenser/internal/middleware"
	"expenser/internal/models"
	"expenser/internal/templates"
	"expenser/internal/utilities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeExpenseStore keeps one expense, ID 7, in whichever section asks.
type fakeExpenseStore struct {
	created, edited *models.Expense
	gotSection      models.Section
}

func (f *fakeExpenseStore) GetSectionTypes(_ context.Context, s models.Section) ([]models.TypeOption, error) {
	f.gotSection = s
	return []models.TypeOption{{ID: 1, Name: "Fuel"}, {ID: 3, Name: "Gas"}}, nil
}
func (f *fakeExpenseStore) GetExpenseByID(_ context.Context, s models.Section, id int, _ uuid.UUID) (*models.Expense, error) {
	f.gotSection = s
	if id != 7 {
		return nil, nil
	}
	return &models.Expense{ID: 7, Section: s, TypeID: 3, Type: "Gas", Amount: 12.5, Date: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)}, nil
}
func (f *fakeExpenseStore) CreateExpense(_ context.Context, e *models.Expense) error {
	e.ID, e.Type, f.created = 8, "Gas", e
	return nil
}
func (f *fakeExpenseStore) EditExpense(_ context.Context, e *models.Expense, _ uuid.UUID) error {
	e.Type, f.edited = "Gas", e
	return nil
}
func (f *fakeExpenseStore) DeleteExpense(_ context.Context, s models.Section, id int, _ uuid.UUID) (bool, error) {
	f.gotSection = s
	return id == 7, nil
}

// serveExpense sends one HTMX request to the house or car routes of an
// ExpenseHandler over store.
func serveExpense(t *testing.T, sec expenseSection, store *fakeExpenseStore, method, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	require.NoError(t, utilities.InitI18n())
	set, err := utilities.ParseTemplates(templates.FS, templates.Patterns...)
	require.NoError(t, err)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.SetHTMLTemplate(set)
	r.Use(middleware.I18nMiddleware(), func(c *gin.Context) {
		middleware.SetUser(c, middleware.User{ID: uuid.New(), Name: "Miro"})
	})
	h := &ExpenseHandler{sec: sec, store: store}
	g := r.Group("/" + string(sec.section))
	g.POST("/expenses", wrap(h.Create))
	g.GET("/expenses/edit/:id", wrap(h.GetEditForm))
	g.PUT("/expenses/:id", wrap(h.Edit))
	g.GET("/expenses/delete/:id", wrap(h.GetDeleteConfirm))
	g.DELETE("/expenses/:id", wrap(h.Delete))
	g.GET("/expenses/metadata", wrap(h.GetMetadataFields))

	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func expenseForm(typeID string) url.Values {
	return url.Values{"typeID": {typeID}, "amount": {"40"}, "date": {"2026-11-02"}, "liters": {"20"}, "pricePerLiter": {"2"}}
}

func TestExpenseCreateSavesInItsSection(t *testing.T) {
	for _, sec := range []expenseSection{houseSection, carSection} {
		store := &fakeExpenseStore{}
		w := serveExpense(t, sec, store, http.MethodPost, "/"+string(sec.section)+"/expenses", expenseForm("1"))
		assert.Equal(t, http.StatusCreated, w.Code, sec.section)
		require.NotNil(t, store.created)
		assert.Equal(t, sec.section, store.created.Section)
		assert.Equal(t, "expenses-changed", w.Header().Get("HX-Trigger"))
	}
	store := &fakeExpenseStore{}
	serveExpense(t, carSection, store, http.MethodPost, "/car/expenses", expenseForm("1"))
	assert.JSONEq(t, `{"liters":20,"price_per_liter":2}`, string(store.created.Metadata), "car type 1 is fuel")
	serveExpense(t, houseSection, store, http.MethodPost, "/house/expenses", expenseForm("1"))
	assert.JSONEq(t, `{"kWh_day":0,"kWh_night":0,"price_day":0,"price_night":0}`, string(store.created.Metadata), "house type 1 is electricity")
}

func TestExpenseEditMessages(t *testing.T) {
	w := serveExpense(t, houseSection, &fakeExpenseStore{}, http.MethodPut, "/house/expenses/7", expenseForm("3"))
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Expense with ID: 7 updated", "house names the expense by its ID")

	w = serveExpense(t, carSection, &fakeExpenseStore{}, http.MethodPut, "/car/expenses/7", expenseForm("3"))
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Gas: ", "car names it by type and amount")
}

func TestExpenseEditFormAndDelete(t *testing.T) {
	for _, sec := range []expenseSection{houseSection, carSection} {
		s := string(sec.section)
		store := &fakeExpenseStore{}
		w := serveExpense(t, sec, store, http.MethodGet, "/"+s+"/expenses/edit/7", nil)
		assert.Equal(t, http.StatusOK, w.Code, s)
		assert.Equal(t, sec.section, store.gotSection)

		w = serveExpense(t, sec, store, http.MethodGet, "/"+s+"/expenses/edit/9", nil)
		assert.Equal(t, http.StatusNotFound, w.Code, s)

		w = serveExpense(t, sec, store, http.MethodGet, "/"+s+"/expenses/delete/7", nil)
		assert.Equal(t, http.StatusOK, w.Code, s)
		assert.Contains(t, w.Body.String(), "/"+s+"/expenses/7", "confirm deletes in the section")

		w = serveExpense(t, sec, store, http.MethodDelete, "/"+s+"/expenses/7", nil)
		assert.Equal(t, http.StatusOK, w.Code, s)
		w = serveExpense(t, sec, store, http.MethodDelete, "/"+s+"/expenses/9", nil)
		assert.Equal(t, http.StatusNoContent, w.Code, s)
	}
}

func TestExpenseMetadataFields(t *testing.T) {
	w := serveExpense(t, carSection, &fakeExpenseStore{}, http.MethodGet, "/car/expenses/metadata?typeID=1", nil)
	assert.Contains(t, w.Body.String(), "pricePerLiter")
	w = serveExpense(t, houseSection, &fakeExpenseStore{}, http.MethodGet, "/house/expenses/metadata?typeID=1", nil)
	assert.Contains(t, w.Body.String(), "kWhDay")
	w = serveExpense(t, carSection, &fakeExpenseStore{}, http.MethodGet, "/car/expenses/metadata?typeID=4", nil)
	assert.Empty(t, w.Body.String(), "car wash has no fields")
}
