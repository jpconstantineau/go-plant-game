package plant

import "slices"

// Offer is a read-only projection. The sales desk recalculates it when booking.
type Offer struct {
	AlternativeFor    string `json:",omitempty"`
	Code, Name, Buyer string
	Earned, Qty       int
	Prepay            int64
	product           Product
	stock             []int
}

// Use physical arrivals, including the current minute. Orders are booked before
// process records same-minute receipts and deadlines. Never count a dispatch.
func (w *World) customerHistory(t int) (map[string]int, map[string][]int) {
	m := w.Market
	type receipts struct {
		code   string
		timely int
	}
	delivered := make([]receipts, len(m.Orders))
	stock := make(map[string][]int)
	for i, j := range m.Jobs {
		code := j.Recipe.Code
		if j.Order == 0 {
			if !j.Cancelled && j.Depart == 0 && j.Paid {
				stock[code] = append(stock[code], i)
			}
			continue
		}
		d := &delivered[j.Order-1]
		d.code = code
		if j.Arrival > 0 && j.Arrival <= min(t, m.Orders[j.Order-1].Due) {
			d.timely += j.units()
		}
	}
	runs := make(map[string]int)
	for i, o := range m.Orders {
		d := delivered[i]
		if d.timely == o.Qty {
			runs[d.code] = min(2, runs[d.code]+1)
		} else if o.Due <= t || o.Missed {
			runs[d.code] = 0
		}
	}
	return runs, stock
}
func (w *World) outlook(t int) []Offer {
	p := w.Portfolio
	runs, stock := w.customerHistory(t)
	cash := max(int64(0), w.Cash-w.Site.Reserved)
	var offers []Offer
	catalog := w.salesCatalog()
	var alternatives map[string]string
	trust := w.buyerTrust(t)
	if w.Mode == "Workshop" {
		catalog, alternatives = w.customerInquiries(catalog, t, trust)
	}
	for _, product := range catalog {
		r := product.Recipe
		if !slices.Contains(p.Selected, r.Code) {
			continue
		}
		earned := 1 << runs[r.Code]
		if w.Mode == "Workshop" {
			earned = min(earned, trustLimit(trust[buyers[r.Family]]))
		}
		target := min(earned, 1<<p.RepeatPolicy)
		held := stock[r.Code][:min(target, len(stock[r.Code]))]
		buy := min(target-len(held), int(cash/r.Cost))
		cost := int64(buy) * r.Cost
		cash -= cost
		buyer := ""
		if w.Mode == "Workshop" {
			buyer = buyers[r.Family]
		}
		offers = append(offers, Offer{AlternativeFor: alternatives[r.Code], Buyer: buyer, Code: r.Code, Name: r.Name, Earned: earned, Qty: len(held) + buy, Prepay: cost, product: product, stock: held})
	}
	return offers
}

// The customer group pays for one short-run setup per booking window.
// Splitting a load or changing the catalog cannot earn it twice.
func (w *World) paySetup(index int) {
	m := w.Market
	o := &m.Orders[index]
	for _, prior := range m.Orders {
		if prior.SetupPaid && prior.AcceptedAt/180 == o.AcceptedAt/180 {
			return
		}
	}
	for _, j := range m.Jobs {
		if j.Order == index+1 && j.Depart == 0 {
			return
		}
	}
	o.SetupPaid = true
	w.bookCash("Dispatch setup fee", 80000)
	w.Site.Credit.repay(w.Cash, w.Site.Reserved+94800, w.pay)
}

func (w *World) orderChanged() bool {
	if w.Time%60 != 0 || w.Market == nil {
		return false
	}
	t := w.Time / 60
	for _, o := range w.Market.Orders {
		if o.AcceptedAt == t || o.Due == t && o.Missed {
			return true
		}
	}
	for _, j := range w.Market.Jobs {
		if j.Depart == t || j.Arrival == t {
			return true
		}
	}
	return false
}
