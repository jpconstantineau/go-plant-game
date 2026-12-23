package plant

import "fmt"

// Times in simulated minutes. The external supplier operates continuously.
// Jobs purchase a complete kit once. The customer's lead time and the
// supplier's commitment are independent.
type KitOrder struct {
	Truck, Stage                                                      string `json:",omitempty"`
	Job, Parts, Road, Loading, Depart, Gate, Unload, Received, Return int    `json:",omitempty"`
	Supplier                                                          string
	Placed, Start, Finish, Promise, ETA, Expected                     int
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
		if prev.Received > 0 || prev.Road == 0 && prev.ETA <= t {
			delay = (3*delay + max(prev.Received, prev.ETA) - prev.Promise + 2) / 4
		}
	}
	// Three components per production minute. The base lead already
	// includes one isolated kit's build time plus its transport.
	parts := len(j.Recipe.Parts) * j.units()
	work := (parts + 2) / 3
	j.Purchase = &KitOrder{Job: j.ID, Parts: parts, Road: max(1, p.Lead-work-2), Stage: "Production", Supplier: name, Placed: t, Start: start, Finish: start + work, Promise: t + p.Lead, ETA: start + p.Lead, Expected: t + p.Lead + delay}
	return j.Purchase.ETA
}

// One six-part pallet per lorry. A vehicle is unavailable until its
// empty return ends. Vendor clocks run outside the plant shift.
func (w *World) receiving(t int) {
	m := w.Market
	var trips []*KitOrder
	for i := range m.Jobs {
		if q := m.Jobs[i].Purchase; q != nil && q.Road > 0 && q.Stage != "Returned" {
			trips = append(trips, q)
		}
	}
	for i := range m.SpareRuns {
		if q := &m.SpareRuns[i]; q.Stage != "Returned" {
			trips = append(trips, q)
		}
	}
	if len(trips) == 0 {
		return
	}
	used := map[string]bool{}
	for _, q := range trips {
		if q.Stage != "Reject return" && q.Return > 0 && q.Return <= t {
			q.Stage = "Returned"
			continue
		}
		if q.Truck != "" {
			used[q.Truck] = true
		}
	}
	var first *KitOrder
	occupied := false
	for _, q := range trips {
		if q.Received > 0 || q.Finish > t {
			continue
		}
		if q.Truck == "" {
			q.Stage = "Awaiting truck"
			for n := 1; n <= 2 && q.Parts <= 6; n++ {
				id := fmt.Sprintf("%s %d", q.Supplier, n)
				if used[id] {
					continue
				}
				q.Truck = id
				used[id] = true
				q.Loading = t
				q.Depart = t + 1
				q.Gate = w.roadTrip(q.Depart, q.Road)
				q.Stage = "Loading"
				break
			}
			if q.Truck == "" {
				q.ETA = t + q.Road + 3
				continue
			}
		}
		if t == q.Depart {
			q.Stage = "On road"
			w.placeFreight(q, "Supplier truck")
		}
		if t < q.Gate {
			q.ETA = q.Gate + 1
			continue
		}
		if q.Unload != 0 {
			if w.Factory != nil && (!w.atPost(8, w.Site.door()) || !w.serviceMinute(8)) {
				w.People[8].Duty = "Unload · " + q.Truck
				occupied = true
				continue
			}
			q.Received = t
			q.ETA = t
			q.Return = t + q.Road
			q.Stage = "Returning"
			if q.Job == 0 {
				q.Return = w.roadTrip(t, q.Road)
				w.Site.Spares++
				w.Site.SpareDue = 0
			} else {
				if w.Factory != nil {
					q.Stage = "Inspection"
					q.Return = 0
					if w.Site.Greenfield {
						q.Stage = "At door"
					}
					w.placeFreight(q, q.Stage)
				} else {
					w.placeFreight(q, "Inbound")
				}
			}
			continue
		}
		q.Stage = "Dock queue"
		q.ETA = t + 1
		if first == nil || q.Gate < first.Gate {
			first = q
		}
	}
	// The receiver has one berth. Start only if a full staffed minute
	// remains and the complete pallet will fit.
	if occupied || first == nil || len(w.People) < 9 || w.People[8].Role != "Receiver" || !w.atPost(8, w.Site.door()) {
		return
	}
	if w.Site.Greenfield {
		for _, q := range trips {
			if q.Stage == "At door" || q.Stage == "Dock transfer" || q.Stage == "Rejected" || q.Stage == "Quarantine" {
				return
			}
		}
	}
	if w.Site.BayLimit-w.receivingOccupancy(t) < first.Parts {
		return
	}
	first.Unload = t
	first.Stage = "Unloading"
	w.People[8].Duty = "Unload · " + first.Truck
}

func (w *World) placeFreight(q *KitOrder, place string) {
	if q.Job == 0 {
		return
	}
	for i := range w.Market.Lots {
		l := &w.Market.Lots[i]
		if l.Place != "Rejected at supplier" && l.Claim == q.Job && len(l.Sources) == 0 {
			l.Place = place
			l.Arrive = q.ETA
		}
	}
}

// Reserving a pallet does not create floor space until the forklift
// has physically lifted the whole load off the receiving apron.
func (w *World) receivingOccupancy(t int) int {
	count := 0
	for _, l := range w.Market.Lots {
		if (l.Place == "Inbound" || l.Place == "Inspection" || l.Place == "Quarantine") && l.Arrive <= t {
			count += l.Qty
		}
	}
	for _, v := range w.Site.Fleet {
		if v.Lot == 0 || v.Destination != "Store" || v.Stage != "Approach" && v.Stage != "Load" {
			continue
		}
		claim := w.loadLot(v.Lot).Claim
		for _, l := range w.Market.Lots {
			if l.Claim == claim && (l.ID == v.Lot || l.Place == "Pallet") {
				count += l.Qty
			}
		}
	}
	return count
}
