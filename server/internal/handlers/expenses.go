package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"expenser/internal/models"
	"expenser/internal/services"
	"expenser/internal/utilities"

	"github.com/gin-gonic/gin"
)

// expenseSection is what differs between the house and car sections'
// pages: which section they show, and their templates.
type expenseSection struct {
	section    models.Section
	page       string // the full page
	current    string // the month view, for HTMX requests
	createForm string
	editForm   string
	saved      string // the expense's row and success modal after an edit
	deleted    string // the success modal after a delete
	// updateByID: the edit's success message names the expense by its ID
	// (house) rather than by its type and amount (car).
	updateByID bool
}

var houseSection = expenseSection{
	section:    models.SectionHouse,
	page:       utilities.Templates.Pages.House,
	current:    utilities.Templates.Components.HouseCurrent,
	createForm: utilities.Templates.Components.CreateHouseExpForm,
	editForm:   utilities.Templates.Components.EditHouseExpForm,
	saved:      utilities.Templates.Responses.CreateHouseExp,
	deleted:    utilities.Templates.Responses.DeleteHouseExp,
	updateByID: true,
}

var carSection = expenseSection{
	section:    models.SectionCar,
	page:       utilities.Templates.Pages.Car,
	current:    utilities.Templates.Components.CarCurrent,
	createForm: utilities.Templates.Components.CreateCarExpForm,
	editForm:   utilities.Templates.Components.EditCarExpForm,
	saved:      utilities.Templates.Responses.CreateCarExp,
	deleted:    utilities.Templates.Responses.DeleteCarExp,
}

// ExpenseHandler serves the house or car section: month view and expense
// forms.
type ExpenseHandler struct {
	sec    expenseSection
	store  ExpenseStore
	months *services.MonthViewService
}

// GetHome renders the section's page for the month in the query string.
func (h *ExpenseHandler) GetHome(c *gin.Context) error {
	pageData, err := h.monthView(c)
	if err != nil {
		return err
	}
	renderPage(c, h.sec.page, pageData)
	return nil
}

// GetCurrentMonth renders the month's summary and expenses. HTMX requests
// get only the month view; full page loads get the whole page.
func (h *ExpenseHandler) GetCurrentMonth(c *gin.Context) error {
	pageData, err := h.monthView(c)
	if err != nil {
		return err
	}
	renderView(c, h.sec.current, h.sec.page, pageData)
	return nil
}

// GetCreateForm renders the form for a new expense.
func (h *ExpenseHandler) GetCreateForm(c *gin.Context) error {
	types, err := h.store.GetSectionTypes(c.Request.Context(), h.sec.section)
	if err != nil {
		return err
	}
	c.HTML(http.StatusOK, h.sec.createForm, gin.H{
		"Types": types,
		"Lang":  currentLang(c),
		"Date":  time.Now().Format(utilities.DateFormats.HTML),
		"Month": time.Now().Format(utilities.DateFormats.MonthOnly), // latest month a backfill may reach
	})
	return nil
}

// GetMetadataFields returns the extra form fields of the chosen type (none
// for types without metadata).
func (h *ExpenseHandler) GetMetadataFields(c *gin.Context) error {
	typeID, _ := strconv.Atoi(c.Query("typeID"))
	return renderMetadataFields(c, models.MetadataKinds(h.sec.section)[typeID].Form)
}

// parseForm reads the fields shared by the create and edit forms.
func (h *ExpenseHandler) parseForm(c *gin.Context) (*models.Expense, error) {
	if err := c.Request.ParseForm(); err != nil {
		return nil, badRequest("error.invalid_form", err)
	}
	f, err := parseExpenseFields(c.Request.PostForm)
	if err != nil {
		return nil, err
	}
	return &models.Expense{
		Section:        h.sec.section,
		TypeID:         f.TypeID,
		Amount:         f.Amount,
		DiscountAmount: f.Discount,
		Date:           f.Date,
		Notes:          f.Notes,
		Metadata:       parseMetadata(c, models.MetadataKinds(h.sec.section), f.TypeID),
	}, nil
}

// Create saves a new expense and pops up a success message; the month view
// reloads on the expenses-changed event.
func (h *ExpenseHandler) Create(c *gin.Context) error {
	lang := currentLang(c)
	e, err := h.parseForm(c)
	if err != nil {
		return err
	}
	e.CreatedBy = currentUserID(c)
	if err := h.store.CreateExpense(c.Request.Context(), e); err != nil {
		return err
	}
	expensesChanged(c)
	renderSuccess(c, http.StatusCreated, utilities.T(lang, "modal.create_success"), e.Type+": "+utilities.Money(e.Amount))
	return nil
}

// expense is the user's expense with the ID in the path, or a not-found
// error.
func (h *ExpenseHandler) expense(c *gin.Context) (*models.Expense, error) {
	id, err := paramID(c)
	if err != nil {
		return nil, err
	}
	e, err := h.store.GetExpenseByID(c.Request.Context(), h.sec.section, id, currentUserID(c))
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, notFound("error.expense_not_found")
	}
	return e, nil
}

// GetEditForm renders the edit form filled in with the expense.
func (h *ExpenseHandler) GetEditForm(c *gin.Context) error {
	e, err := h.expense(c)
	if err != nil {
		return err
	}
	types, err := h.store.GetSectionTypes(c.Request.Context(), h.sec.section)
	if err != nil {
		return err
	}
	c.HTML(http.StatusOK, h.sec.editForm, &models.EditExpenseFormData{
		Expense:  e,
		Types:    types,
		Metadata: e.UnmarshalMetadata(),
		Lang:     currentLang(c),
	})
	return nil
}

// Edit saves the edited expense and returns its row with a success message.
func (h *ExpenseHandler) Edit(c *gin.Context) error {
	lang := currentLang(c)
	id, err := paramID(c)
	if err != nil {
		return err
	}
	e, err := h.parseForm(c)
	if err != nil {
		return err
	}
	e.ID = id
	if err := h.store.EditExpense(c.Request.Context(), e, currentUserID(c)); err != nil {
		return err
	}

	message := e.Type + ": " + utilities.Money(e.Amount)
	if h.sec.updateByID {
		message = fmt.Sprintf(utilities.T(lang, "modal.update_success_message"), e.ID)
	}
	expensesChanged(c)
	c.HTML(http.StatusCreated, h.sec.saved, &models.ExpenseResponse{
		Expense: e,
		Modal:   &models.ModalContent{Title: utilities.T(lang, "modal.update_success"), Message: message, Lang: lang},
		Lang:    lang,
	})
	return nil
}

// GetDeleteConfirm asks before deleting the expense.
func (h *ExpenseHandler) GetDeleteConfirm(c *gin.Context) error {
	lang := currentLang(c)
	e, err := h.expense(c)
	if err != nil {
		return err
	}
	c.HTML(http.StatusOK, utilities.Templates.Components.ModalConfirm, &models.ModalConfirmContent{
		Title:    utilities.T(lang, "modal.delete_confirm"),
		Method:   "DELETE",
		Endpoint: template.URL(fmt.Sprintf("/%s/expenses/%v", h.sec.section, e.ID)),
		Target:   fmt.Sprintf("#exp-%v", e.ID),
		Message: fmt.Sprintf(utilities.T(lang, "modal.delete_expense_message"),
			utilities.T(lang, "type."+e.Type), e.Amount, utilities.CurrencySymbol(), e.Date.Format("02.01.2006")),
		ConfirmLabel: utilities.T(lang, "common.delete"),
		Lang:         lang,
	})
	return nil
}

// Delete removes the expense. It answers 204 No Content when the user has
// no such expense.
func (h *ExpenseHandler) Delete(c *gin.Context) error {
	lang := currentLang(c)
	id, err := paramID(c)
	if err != nil {
		return err
	}
	deleted, err := h.store.DeleteExpense(c.Request.Context(), h.sec.section, id, currentUserID(c))
	if err != nil {
		return err
	}
	if !deleted {
		c.Status(http.StatusNoContent)
		return nil
	}
	expensesChanged(c)
	c.HTML(http.StatusOK, h.sec.deleted, &models.ExpenseResponse{
		Modal: &models.ModalContent{
			Title:   utilities.T(lang, "modal.delete_success"),
			Message: fmt.Sprintf(utilities.T(lang, "modal.delete_success_message"), id),
			Lang:    lang,
		},
		Lang: lang,
	})
	return nil
}

// monthView builds the page for the month, search and type filter in the
// request's query string (current month when missing).
func (h *ExpenseHandler) monthView(c *gin.Context) (*models.MonthView, error) {
	now := time.Now()
	ym := services.ParseYearMonth(c.Query("month"), now)
	return h.months.ForSection(c.Request.Context(), h.sec.section, currentUserID(c), ym, monthFilter(c), currentLang(c), now)
}
