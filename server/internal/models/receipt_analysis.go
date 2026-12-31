package models

import (
	"math"
	"sort"
	"strings"
	"time"
)

type ReceiptItem struct {
	// ArticleNumber is the product's number printed on the line (Metro), or
	// "" on receipts that don't print one.
	ArticleNumber   string  `json:"article_number"`
	Name            string  `json:"name"`
	Quantity        float64 `json:"quantity"`
	UnitPrice       float64 `json:"unit_price"`
	DiscountPerUnit float64 `json:"discount_per_unit"`
	TotalPrice      float64 `json:"total_price"`
	TotalDiscount   float64 `json:"total_discount"`
	Category        string  `json:"category"`
	// Unit and UnitSize say what one counted quantity is: "kg", "l" or
	// "pc" and how many of it ("" and 0 when unknown).
	Unit     string  `json:"unit"`
	UnitSize float64 `json:"unit_size"`
	// Columns copied from invoices that print them (Metro), 0 elsewhere.
	// ApplyColumns works the quantity and discount out from these.
	UnitsPerPack float64 `json:"units_per_pack"`
	Packs        float64 `json:"packs"`
	NetPrice     float64 `json:"net_price"`
	NetDiscount  float64 `json:"net_discount"`
}

// Discount is a discount printed apart from its items (e.g. Kaufland's
// "XTRA отстъпка -3,73 / Позиции:19,15"). Positions are the 1-based numbers
// of the items it applies to, in printed order.
type Discount struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Positions   []int   `json:"positions"`
}

type Totals struct {
	TotalEUR     float64 `json:"total_eur"`
	TotalBGN     float64 `json:"total_bgn"`
	ExchangeRate float64 `json:"exchange_rate"`
}

type ReceiptAnalysis struct {
	Store     string `json:"store"`
	Address   string `json:"address"`
	VATNumber string `json:"vat_number"`
	// PurchasedAt is the date and time printed on the receipt, as
	// YYYY-MM-DDTHH:MM, or "" when there is none.
	PurchasedAt string        `json:"purchased_at"`
	Items       []ReceiptItem `json:"items"`
	Discounts   []Discount    `json:"discounts"`
	Totals      Totals        `json:"totals"`
	// PageNetTotal is the net page total Metro prints ("Стр. Общо"), or 0.
	PageNetTotal float64 `json:"page_net_total"`
}

// ApplyDiscounts puts each separately printed discount onto the items it
// names, so item totals add up to what was paid. One item gets the whole
// discount; several share it in proportion to their prices, in whole cents
// that add up exactly. A discount is left out (and returned) when its
// positions don't fit the items, when one of them already has a discount of
// its own (it was probably counted already), or when it is more than the
// items cost.
func (a *ReceiptAnalysis) ApplyDiscounts() (unassigned []Discount) {
	for _, d := range a.Discounts {
		if !a.applyDiscount(d) {
			unassigned = append(unassigned, d)
		}
	}
	return unassigned
}

func cents(v float64) int64 { return int64(math.Round(v * 100)) }

func (a *ReceiptAnalysis) applyDiscount(d Discount) bool {
	amount := cents(math.Abs(d.Amount))
	if amount == 0 || len(d.Positions) == 0 {
		return false
	}
	seen := map[int]bool{}
	weights := make([]int64, len(d.Positions))
	var total int64
	for i, pos := range d.Positions {
		if pos < 1 || pos > len(a.Items) || seen[pos] {
			return false
		}
		seen[pos] = true
		item := a.Items[pos-1]
		if item.TotalDiscount != 0 {
			return false
		}
		weights[i] = cents(item.TotalPrice)
		total += weights[i]
	}
	if total <= 0 || amount > total {
		return false
	}

	// Largest-remainder split: floor shares, then hand out the leftover
	// cents to the biggest remainders (first listed wins a tie).
	shares := make([]int64, len(weights))
	rems := make([]int64, len(weights))
	var given int64
	for i, w := range weights {
		shares[i] = amount * w / total
		rems[i] = amount * w % total
		given += shares[i]
	}
	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool { return rems[order[x]] > rems[order[y]] })
	for i := int64(0); i < amount-given; i++ {
		shares[order[i]]++
	}

	for i, pos := range d.Positions {
		item := &a.Items[pos-1]
		item.TotalDiscount = float64(shares[i]) / 100
		if item.Quantity > 0 {
			item.DiscountPerUnit = math.Round(item.TotalDiscount/item.Quantity*10000) / 10000
		}
	}
	return true
}

// ApplyColumns settles what the reader tends to get wrong on invoices with
// net and VAT-inclusive columns. The quantity is units per pack times packs,
// and a discount copied from the net column gets the item's own VAT added.
func (a *ReceiptAnalysis) ApplyColumns() {
	for i := range a.Items {
		item := &a.Items[i]
		if item.UnitsPerPack > 0 && item.Packs > 0 {
			item.Quantity = math.Round(item.UnitsPerPack*item.Packs*1000) / 1000
		}
		net := math.Abs(item.NetDiscount)
		if cents(net) != 0 && cents(item.TotalDiscount) == cents(net) && item.NetPrice > 0 && item.TotalPrice > item.NetPrice {
			item.TotalDiscount = float64(cents(net*item.TotalPrice/item.NetPrice)) / 100
		}
	}
}

// MergeRepeatedItems combines items with the same article number into the
// first of them, adding up quantities, prices and discounts. The per-unit
// amounts of numbered items are worked out from the totals: the unit price
// such receipts print is without VAT. Items without a number are left alone,
// and so are those whose unit price differs: their number was misread.
//
// Call it after ApplyDiscounts, whose positions are those printed.
func (a *ReceiptAnalysis) MergeRepeatedItems() {
	merged := make([]ReceiptItem, 0, len(a.Items))
	index := map[string]int{} // article number to its place in merged
	for _, item := range a.Items {
		item.ArticleNumber = strings.TrimSpace(item.ArticleNumber)
		if item.ArticleNumber == "" {
			merged = append(merged, item)
			continue
		}
		i, seen := index[item.ArticleNumber]
		if !seen {
			index[item.ArticleNumber] = len(merged)
			merged = append(merged, item)
			continue
		}
		first := &merged[i]
		if !sameUnitPrice(*first, item) {
			merged = append(merged, item)
			continue
		}
		first.Quantity = math.Round((first.Quantity+item.Quantity)*1000) / 1000
		first.TotalPrice = float64(cents(first.TotalPrice)+cents(item.TotalPrice)) / 100
		first.TotalDiscount = float64(cents(first.TotalDiscount)+cents(item.TotalDiscount)) / 100
		first.NetPrice = float64(cents(first.NetPrice)+cents(item.NetPrice)) / 100
		first.NetDiscount = float64(cents(math.Abs(first.NetDiscount))+cents(math.Abs(item.NetDiscount))) / 100
		if first.Unit == "" {
			first.Unit, first.UnitSize = item.Unit, item.UnitSize
		}
	}
	for i := range merged {
		item := &merged[i]
		if item.ArticleNumber != "" && item.Quantity > 0 {
			item.UnitPrice = float64(cents(item.TotalPrice/item.Quantity)) / 100
			item.DiscountPerUnit = math.Round(item.TotalDiscount/item.Quantity*10000) / 10000
		}
	}
	a.Items = merged
}

// sameUnitPrice reports whether two items cost the same per unit, give or
// take the 3% that rounding makes on small weighed amounts.
func sameUnitPrice(a, b ReceiptItem) bool {
	x, y := a.TotalPrice*b.Quantity, b.TotalPrice*a.Quantity
	return math.Abs(x-y) <= 0.03*math.Max(math.Abs(x), math.Abs(y))
}

// PageTotalMismatch compares the items' net amounts with the net total
// printed on the page. A mismatch means a line was missed or misread. It is
// never reported when no page total was read.
func (a *ReceiptAnalysis) PageTotalMismatch() (itemsNet float64, mismatch bool) {
	if a.PageNetTotal <= 0 {
		return 0, false
	}
	var sum int64
	for _, item := range a.Items {
		sum += cents(item.NetPrice) - cents(math.Abs(item.NetDiscount))
	}
	return float64(sum) / 100, sum != cents(a.PageNetTotal)
}

// receiptTimeLayouts are the forms PurchasedAt is accepted in.
var receiptTimeLayouts = []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05"}

// PurchaseTime is when the receipt says the shopping happened, in now's
// location. A printed date without a time counts as noon. found is false,
// and the time is now, when no date was printed, it can't be parsed, or
// it isn't believable: after today, or more than a year ago (a misread).
func (a *ReceiptAnalysis) PurchaseTime(now time.Time) (t time.Time, found bool) {
	loc := now.Location()
	parsed, ok := time.Time{}, false
	for _, layout := range receiptTimeLayouts {
		if p, err := time.ParseInLocation(layout, a.PurchasedAt, loc); err == nil {
			parsed, ok = p, true
			break
		}
	}
	if !ok {
		d, err := time.ParseInLocation("2006-01-02", a.PurchasedAt, loc)
		if err != nil {
			return now, false
		}
		parsed = d.Add(12 * time.Hour)
	}
	y, m, d := now.Date()
	endOfToday := time.Date(y, m, d+1, 0, 0, 0, 0, loc)
	if !parsed.Before(endOfToday) || parsed.Before(now.AddDate(-1, 0, 0)) {
		return now, false
	}
	return parsed, true
}

// Sums adds up the items: what they cost before discounts, and the
// discounts on them. What was paid is subtotal - discount.
func (a *ReceiptAnalysis) Sums() (subtotal, discount float64) {
	for _, item := range a.Items {
		subtotal += item.TotalPrice
		discount += item.TotalDiscount
	}
	return subtotal, discount
}
