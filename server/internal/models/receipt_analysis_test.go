package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kauflandItems() []ReceiptItem {
	items := make([]ReceiptItem, 50)
	for i := range items {
		items[i] = ReceiptItem{Name: "x", Quantity: 1, UnitPrice: 1, TotalPrice: 1}
	}
	set := func(pos int, name string, qty, total float64) {
		items[pos-1] = ReceiptItem{Name: name, Quantity: qty, UnitPrice: total / qty, TotalPrice: total}
	}
	set(5, "спагети 500г", 2, 3.06)
	set(11, "La Molisana", 1, 2.14)
	set(15, "Always 24бр", 1, 6.21)
	set(18, "Nutella", 1, 8.69)
	set(19, "Always дам.", 1, 6.21)
	set(36, "Захар", 2, 2.64)
	return items
}

func TestApplyDiscountsByPosition(t *testing.T) {
	a := ReceiptAnalysis{Items: kauflandItems(), Discounts: []Discount{
		{Description: "XTRA отстъпка", Amount: -3.73, Positions: []int{19, 15}},
		{Description: "XTRA отстъпка", Amount: 1.30, Positions: []int{5, 11}},
		{Description: "XTRA отстъпка", Amount: 2.40, Positions: []int{18}},
		{Description: "XTRA отстъпка", Amount: 1.14, Positions: []int{36}},
	}}
	left := a.ApplyDiscounts()
	assert.Empty(t, left)

	it := func(pos int) ReceiptItem { return a.Items[pos-1] }
	assert.InDelta(t, 2.40, it(18).TotalDiscount, 1e-9, "one item gets it all")
	assert.InDelta(t, 2.40, it(18).DiscountPerUnit, 1e-9)
	assert.InDelta(t, 1.14, it(36).TotalDiscount, 1e-9)
	assert.InDelta(t, 0.57, it(36).DiscountPerUnit, 1e-9, "per unit for 2 units")

	assert.InDelta(t, 0.77, it(5).TotalDiscount, 1e-9, "split by price: 3.06 of 5.20")
	assert.InDelta(t, 0.53, it(11).TotalDiscount, 1e-9)
	assert.InDelta(t, 3.73, it(15).TotalDiscount+it(19).TotalDiscount, 1e-9, "the parts add up to the cent")
	assert.InDelta(t, 1.86, it(15).TotalDiscount, 0.011)
	assert.InDelta(t, 1.86, it(19).TotalDiscount, 0.011)
	assert.Zero(t, it(1).TotalDiscount, "untouched items")
}

func TestApplyDiscountsLeavesDoubtfulOnesUnassigned(t *testing.T) {
	items := func() []ReceiptItem {
		return []ReceiptItem{{Name: "a", Quantity: 1, TotalPrice: 2}, {Name: "b", Quantity: 1, TotalPrice: 3, TotalDiscount: 0.5}}
	}
	for name, d := range map[string]Discount{
		"no positions":            {Amount: 1},
		"position past the end":   {Amount: 1, Positions: []int{3}},
		"position zero":           {Amount: 1, Positions: []int{0}},
		"repeated position":       {Amount: 1, Positions: []int{1, 1}},
		"already discounted item": {Amount: 0.5, Positions: []int{2}},
		"more than the items":     {Amount: 2.5, Positions: []int{1}},
	} {
		t.Run(name, func(t *testing.T) {
			a := ReceiptAnalysis{Items: items(), Discounts: []Discount{d}}
			left := a.ApplyDiscounts()
			require.Len(t, left, 1)
			assert.Zero(t, a.Items[0].TotalDiscount)
			assert.Equal(t, 0.5, a.Items[1].TotalDiscount, "an item's own discount is kept, not doubled")
		})
	}
}

func TestReceiptPurchaseTime(t *testing.T) {
	sofia, err := time.LoadLocation("Europe/Sofia")
	require.NoError(t, err)
	now := time.Date(2026, 11, 12, 18, 30, 0, 0, sofia)

	for name, tc := range map[string]struct {
		printed string
		want    time.Time
		found   bool
	}{
		"date and time":     {"2026-11-10T14:05", time.Date(2026, 11, 10, 14, 5, 0, 0, sofia), true},
		"with seconds":      {"2026-11-10T14:05:31", time.Date(2026, 11, 10, 14, 5, 31, 0, sofia), true},
		"space separated":   {"2026-11-10 14:05", time.Date(2026, 11, 10, 14, 5, 0, 0, sofia), true},
		"date only: noon":   {"2026-11-10", time.Date(2026, 11, 10, 12, 0, 0, 0, sofia), true},
		"later today":       {"2026-11-12T20:00", time.Date(2026, 11, 12, 20, 0, 0, 0, sofia), true},
		"not printed":       {"", now, false},
		"unreadable":        {"10.11.2026", now, false},
		"future: misread":   {"2026-12-10T14:05", now, false},
		"over a year: typo": {"2025-11-10T14:05", now, false},
	} {
		got, found := (&ReceiptAnalysis{PurchasedAt: tc.printed}).PurchaseTime(now)
		assert.Equal(t, tc.found, found, name)
		assert.True(t, tc.want.Equal(got), "%s: got %v", name, got)
	}
}

func TestReceiptSums(t *testing.T) {
	a := &ReceiptAnalysis{Items: []ReceiptItem{
		{TotalPrice: 7.92, TotalDiscount: 1.2},
		{TotalPrice: 2.9},
		{TotalPrice: 0.1, TotalDiscount: 0.1},
	}}
	subtotal, discount := a.Sums()
	assert.InDelta(t, 10.92, subtotal, 1e-9, "before discounts")
	assert.InDelta(t, 1.3, discount, 1e-9)
}

// Metro prints a product again for every pack scanned, each with its own
// discount line.
func TestMergeRepeatedItems(t *testing.T) {
	butter := ReceiptItem{ArticleNumber: "3800234243382", Name: "250Г КРАВЕ МАСЛО", Quantity: 1, UnitPrice: 2.12, TotalPrice: 2.54, TotalDiscount: 0.94, Category: "Butter"}
	sized := butter
	sized.Unit, sized.UnitSize = "kg", 0.25
	a := ReceiptAnalysis{Items: []ReceiptItem{
		butter,
		{Name: "Торбичка", Quantity: 1, UnitPrice: 0.1, TotalPrice: 0.1},
		sized,
		{ArticleNumber: "5941000032774", Name: "230Г RUFFLES СО", Quantity: 4, UnitPrice: 2.33, TotalPrice: 11.20, TotalDiscount: 5},
		{ArticleNumber: " 3800234243382 ", Name: "250Г КРАВЕ МАСЛО", Quantity: 1, UnitPrice: 2.12, TotalPrice: 2.54, TotalDiscount: 0.94},
		{Name: "Торбичка", Quantity: 1, UnitPrice: 0.1, TotalPrice: 0.1},
	}}
	before, discountBefore := a.Sums()
	a.MergeRepeatedItems()
	require.Len(t, a.Items, 4, "items without an article number are never merged")

	got := a.Items[0]
	assert.Equal(t, "250Г КРАВЕ МАСЛО", got.Name)
	assert.Equal(t, "Butter", got.Category)
	assert.Equal(t, 3.0, got.Quantity)
	assert.Equal(t, 7.62, got.TotalPrice)
	assert.Equal(t, 2.82, got.TotalDiscount)
	assert.Equal(t, 2.54, got.UnitPrice, "with VAT, not the printed net price")
	assert.Equal(t, 0.94, got.DiscountPerUnit)
	assert.Equal(t, "kg", got.Unit, "size taken from the line that has one")
	assert.Equal(t, 0.25, got.UnitSize)

	assert.Equal(t, "Торбичка", a.Items[1].Name, "order kept")
	assert.Equal(t, 2.8, a.Items[2].UnitPrice, "a single line gets its VAT price too")
	assert.Equal(t, 1.25, a.Items[2].DiscountPerUnit)

	after, discountAfter := a.Sums()
	assert.InDelta(t, before, after, 1e-9)
	assert.InDelta(t, discountBefore, discountAfter, 1e-9)
}

func TestMergeRepeatedItemsWeighed(t *testing.T) {
	a := ReceiptAnalysis{Items: []ReceiptItem{
		{ArticleNumber: "04337125017603", Name: "ЯБЪЛКИ", Quantity: 0.838, TotalPrice: 0.66},
		{ArticleNumber: "04337125017603", Name: "ЯБЪЛКИ", Quantity: 0.5, TotalPrice: 0.40},
	}}
	a.MergeRepeatedItems()
	require.Len(t, a.Items, 1)
	assert.Equal(t, 1.338, a.Items[0].Quantity)
	assert.Equal(t, 0.79, a.Items[0].UnitPrice)
}

func TestMergeRepeatedItemsWithoutQuantity(t *testing.T) {
	a := ReceiptAnalysis{Items: []ReceiptItem{{ArticleNumber: "1", UnitPrice: 2, TotalPrice: 2}}}
	a.MergeRepeatedItems()
	assert.Equal(t, 2.0, a.Items[0].UnitPrice, "nothing to divide by: left as read")
}

func TestApplyColumns(t *testing.T) {
	a := ReceiptAnalysis{Items: []ReceiptItem{
		{Name: "net discount", Quantity: 4, UnitsPerPack: 2, Packs: 4, NetPrice: 9.48, TotalPrice: 11.36, NetDiscount: 0.96, TotalDiscount: 0.96},
		{Name: "right discount", Quantity: 1, UnitsPerPack: 1, Packs: 1, NetPrice: 9.32, TotalPrice: 11.20, NetDiscount: 4.16, TotalDiscount: 5},
		{Name: "weighed", Quantity: 1, UnitsPerPack: 0.496, Packs: 1, NetPrice: 5.37, TotalPrice: 6.44},
		{Name: "other store", Quantity: 2, TotalPrice: 3, TotalDiscount: 0.5},
	}}
	a.ApplyColumns()
	assert.Equal(t, 8.0, a.Items[0].Quantity)
	assert.Equal(t, 1.15, a.Items[0].TotalDiscount, "VAT added")
	assert.Equal(t, 5.0, a.Items[1].TotalDiscount, "kept as printed")
	assert.Equal(t, 0.496, a.Items[2].Quantity)
	assert.Equal(t, 2.0, a.Items[3].Quantity)
	assert.Equal(t, 0.5, a.Items[3].TotalDiscount)
}

func TestPageTotalMismatch(t *testing.T) {
	a := ReceiptAnalysis{PageNetTotal: 4.55, Items: []ReceiptItem{
		{ArticleNumber: "1", Quantity: 1, NetPrice: 2.12, NetDiscount: 0.78},
		{ArticleNumber: "1", Quantity: 1, NetPrice: 2.12, NetDiscount: -0.78},
		{ArticleNumber: "2", Quantity: 1, NetPrice: 1.87},
	}}
	a.MergeRepeatedItems()
	require.Len(t, a.Items, 2)
	sum, mismatch := a.PageTotalMismatch()
	assert.False(t, mismatch, "merging keeps the net amounts")
	assert.Equal(t, 4.55, sum)

	a.Items = a.Items[:1]
	sum, mismatch = a.PageTotalMismatch()
	assert.True(t, mismatch, "a lost line")
	assert.Equal(t, 2.68, sum)

	a.PageNetTotal = 0
	_, mismatch = a.PageTotalMismatch()
	assert.False(t, mismatch, "no page total printed (other stores)")
}

// A number partly covered in the photo can be read as another product's.
func TestMergeRepeatedItemsKeepsDifferentPricesApart(t *testing.T) {
	a := ReceiptAnalysis{Items: []ReceiptItem{
		{ArticleNumber: "202262630", Name: "276Г МИЛКА", Quantity: 1, UnitPrice: 2.74, TotalPrice: 3.29},
		{ArticleNumber: "202262630", Name: "90Г МИЛКА", Quantity: 2, UnitPrice: 1.74, TotalPrice: 4.18},
	}}
	a.MergeRepeatedItems()
	require.Len(t, a.Items, 2)
	assert.Equal(t, 3.29, a.Items[0].UnitPrice)
	assert.Equal(t, 2.09, a.Items[1].UnitPrice)
}
