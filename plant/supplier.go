package plant

// Times in simulated minutes. The external supplier operates continuously.
// Jobs purchase a complete kit once. The customer's lead time and the
// supplier's commitment are independent.
type KitOrder struct {
	Supplier                                      string
	Placed, Start, Finish, Promise, ETA, Expected int
}

func (w *World) reserveKit(j *Job, p Product, t int) int {
	name := "Atlas Components"
	switch j.Recipe.Family {
	case "Light fixtures", "Packing equipment", "Ventilation fans":
		name = "North Electric"
	case "Tool carts", "Metal cabinets", "Storage systems", "Office furniture":
		name = "Central Fabrication"
	}
	start, delay := t, 0
	for i := range w.Market.Jobs {
		prev := w.Market.Jobs[i].Purchase
		if prev == nil || prev.Supplier != name {
			continue
		}
		start = max(start, prev.Finish)
		if prev.ETA <= t {
			delay = (3*delay + prev.ETA - prev.Promise + 2) / 4
		}
	}
	// Three components per production minute. The base lead already
	// includes one isolated kit's build time plus its transport.
	work := (len(j.Recipe.Parts) + 2) / 3
	j.Purchase = &KitOrder{Supplier: name, Placed: t, Start: start, Finish: start + work, Promise: t + p.Lead, ETA: start + p.Lead, Expected: t + p.Lead + delay}
	return j.Purchase.ETA
}
