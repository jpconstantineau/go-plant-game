package plant

import "slices"

// Each customer has a standing inquiry per product. A request isn't a
// commitment until sales assigns an order number and prepays the materials.
type Inquiry struct {
	Developing                   bool
	Trust                        int
	Code, Product, Family, Buyer string
	Quantity, Order              int
	Materials, Tools, Missing    []string
}

var buyers = map[string]string{
	"Pumps": "Brookside Water", "Geared drives": "Linden Motion", "Metal cabinets": "Beacon Storage",
	"Tool carts": "Bayview Garage", "Office furniture": "Vale Offices", "Light fixtures": "Harbor Lighting",
	"Ventilation fans": "Westwind Air", "Packing equipment": "Atlas Parcel", "Bicycle wheels": "Summit Cycles",
	"Storage systems": "Railway Supply", "Bench work": "Mayfield Repairs",
}

func (w *World) missingTools(r Recipe) []string {
	var missing []string
	for _, step := range r.Steps {
		if !w.canRoute(step.Tool) && !slices.Contains(missing, step.Tool) {
			missing = append(missing, step.Tool)
		}
	}
	return missing
}

func (w *World) requests(t int) []Inquiry {
	runs, _ := w.customerHistory(t)
	pending := w.openAccounts(t)
	trust := w.buyerTrust(t)
	var result []Inquiry
	for _, product := range w.salesCatalog() {
		r := product.Recipe
		order := pending[r.Code]
		if r.Code == "kit" && order == 0 && !slices.Contains(w.Portfolio.Selected, "kit") {
			continue
		}
		score := trust[buyers[r.Family]]
		q := Inquiry{Developing: w.developing(r.Code), Trust: score, Materials: r.Parts, Code: r.Code, Product: r.Name, Family: r.Family, Buyer: buyers[r.Family], Quantity: min(1<<runs[r.Code], trustLimit(score)), Order: order, Missing: w.missingTools(r)}
		for _, step := range r.Steps {
			if !slices.Contains(q.Tools, step.Tool) {
				q.Tools = append(q.Tools, step.Tool)
			}
		}
		if order > 0 {
			q.Quantity = w.Market.Orders[order-1].Qty
		}
		result = append(result, q)
	}
	return result
}
func (w *World) openAccounts(t int) map[string]int {
	pending := map[string]int{}
	for _, j := range w.Market.Jobs {
		if j.Order > 0 && (j.Arrival == 0 || j.Arrival > t) {
			pending[j.Recipe.Code] = j.Order
		}
	}
	return pending
}

// Derive the account from the retained contracts, including old saves.
// A miss damages every variant for that buyer for a full day. A later
// receipt does not erase it. Each miss fades independently.
func (w *World) buyerTrust(t int) map[string]int {
	scores := map[string]int{}
	for _, name := range buyers {
		scores[name] = 100
	}
	for _, o := range w.Market.Orders {
		if !o.Missed || o.Buyer == "" {
			continue
		}
		loss := max(0, 48-(t-o.Due)/30)
		scores[o.Buyer] = max(0, scores[o.Buyer]-loss)
	}
	return scores
}

func trustLimit(score int) int {
	if score < 60 {
		return 1
	}
	if score < 85 {
		return 2
	}
	return 4
}
