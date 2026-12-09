package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"expenser/internal/middleware"
	"expenser/internal/services"
	"expenser/internal/templates"
	"expenser/internal/utilities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingMailer struct{ sent []services.EmailMessage }

func (m *recordingMailer) Send(_ context.Context, msg services.EmailMessage) error {
	m.sent = append(m.sent, msg)
	return nil
}

// sendTestEmail posts the bill form's address to the test-email route of
// handlers built from d, as an HTMX request.
func sendTestEmail(t *testing.T, d Deps) *httptest.ResponseRecorder {
	t.Helper()
	require.NoError(t, utilities.InitI18n())
	set, err := utilities.ParseTemplates(templates.FS, templates.Patterns...)
	require.NoError(t, err)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.SetHTMLTemplate(set)
	h := newHandlers(d)
	r.Use(middleware.I18nMiddleware())
	r.POST("/bills/test-email", func(c *gin.Context) {
		middleware.SetUser(c, middleware.User{ID: uuid.New(), Name: "Miro"})
	}, wrap(h.bills.SendTestEmail))

	form := url.Values{"notify_email": {"someone@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/bills/test-email", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestTestEmailWithoutSMTP(t *testing.T) {
	for name, mailer := range map[string]services.Mailer{"nil": nil, "NoMailer": services.NoMailer{}} {
		t.Run(name, func(t *testing.T) {
			w := sendTestEmail(t, Deps{Mailer: mailer})
			assert.Equal(t, http.StatusServiceUnavailable, w.Code)
			assert.Contains(t, w.Body.String(), "SMTP isn")
		})
	}
}

func TestTestEmailSends(t *testing.T) {
	m := &recordingMailer{}
	w := sendTestEmail(t, Deps{Mailer: m})
	assert.Equal(t, http.StatusOK, w.Code)
	require.Len(t, m.sent, 1)
	assert.Equal(t, "someone@example.com", m.sent[0].To)
}
