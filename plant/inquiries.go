package plant

import "slices"

// Each customer has a standing inquiry per product. A request isn't a
// commitment until sales assigns an order number and prepays the materials.
type Inquiry struct {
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
	var result []Inquiry
	for _, product := range w.salesCatalog() {
		r := product.Recipe
		order := pending[r.Code]
		if r.Code == "kit" && order == 0 && !slices.Contains(w.Portfolio.Selected, "kit") {
			continue
		}
		q := Inquiry{Materials: r.Parts, Code: r.Code, Product: r.Name, Family: r.Family, Buyer: buyers[r.Family], Quantity: 1 << runs[r.Code], Order: order, Missing: w.missingTools(r)}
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
