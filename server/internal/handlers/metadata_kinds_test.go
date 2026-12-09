package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"expenser/internal/models"
	"expenser/internal/templates"
	"expenser/internal/utilities"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every expense type with metadata has form fields to show, and its form
// fills in the struct its stored metadata decodes into.
func TestMetadataKindsAgree(t *testing.T) {
	set, err := utilities.ParseTemplates(templates.FS, templates.Patterns...)
	require.NoError(t, err)
	empty := func(string) string { return "" }
	for section, kinds := range map[string]map[int]models.MetadataKind{"house": models.HouseMetadata, "car": models.CarMetadata} {
		for id, k := range kinds {
			assert.NotNil(t, set.Lookup(k.Form), "%s type %d: template %q", section, id, k.Form)
			assert.Equal(t, reflect.TypeOf(k.New()).Elem(), reflect.TypeOf(k.Parse(empty)), "%s type %d", section, id)
		}
	}
}

func TestParseMetadataFromForm(t *testing.T) {
	form := url.Values{"liters": {"40.5"}, "pricePerLiter": {"2.6"}, "parts": {"brakes"}, "otherParts": {" filter , ,wipers"}, "laborCost": {"30"}}
	parse := func(kinds map[int]models.MetadataKind, typeID int) string {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return string(parseMetadata(c, kinds, typeID))
	}
	assert.JSONEq(t, `{"liters":40.5,"price_per_liter":2.6}`, parse(models.CarMetadata, models.CarFuel))
	assert.JSONEq(t, `{"parts":["brakes","filter","wipers"],"labor_cost":30}`, parse(models.CarMetadata, models.CarMaintenance))
	assert.Empty(t, parse(models.CarMetadata, models.CarWash), "a type without metadata stores none")

	var m models.MaintenanceMetadata
	require.NoError(t, json.Unmarshal([]byte(parse(models.CarMetadata, models.CarMaintenance)), &m))
	assert.Equal(t, models.Expense{Section: models.SectionCar, TypeID: models.CarMaintenance, Metadata: models.Metadata(parse(models.CarMetadata, models.CarMaintenance))}.UnmarshalMetadata(), m)
}
