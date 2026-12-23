package plant

import (
	"slices"
	"strings"
)

func availableLot(place string) bool {
	return place == "Store" || strings.HasPrefix(place, "Output · ")
}

// A feed move owns one vehicle, its licensed driver and one or more lots
// from the same bin for one operation until unload. Times are seconds.
type FeedMove struct {
	From, To, Vehicle                 string
	Driver, Booked, Loaded, Delivered int
	Lots                              []int
}

func (j *Job) source(id int) string {
	for i, op := range j.Operations {
		if op.Output == id {
			if op.Putaway.Delivered > 0 {
				return op.Putaway.To
			}
			return j.station(i)
		}
	}
	return j.partsStore()
}
func (w *World) feed(v *Vehicle, driver int) {
	// A built supermarket inserts two physical trips. The first trip can
	// release a blocked machine even when the downstream inbox is busy.
	if w.Site.asset("WIP rack") != nil && driver != 0 && w.putAway(v, driver) {
		return
	}
	m := w.Market
	for _, ji := range w.queue() {
		j := &m.Jobs[ji]
		if !j.Released || j.Ready > 0 || j.Cancelled {
			continue
		}
		for i := range j.Operations {
			op := &j.Operations[i]
			if op.Station == "" || op.End != 0 {
				continue
			}
			for _, id := range op.Inputs {
				lot := &m.Lots[id-1]
				if !availableLot(lot.Place) {
					continue
				}
				from := j.source(id)
				// Full supermarkets may cross-dock directly into a reserved inbox.
				// The same capable vehicle must still pick up at the real outbox.
				if driver == 0 && (len(lot.Sources) == 0 || w.Site.asset("WIP rack") != nil && !strings.HasPrefix(from, "WIP rack")) {
					continue
				}
				if !w.book(v, id, from, op.Station, "Input · "+op.Station) {
					continue
				}
				v.Feed = FeedMove{From: from, To: op.Station, Vehicle: v.Kind, Driver: driver, Booked: w.Time, Lots: []int{id}}
				for _, other := range op.Inputs {
					x := &m.Lots[other-1]
					if (len(v.Feed.Lots)+1)*j.units() <= v.Capacity && availableLot(x.Place) && j.source(other) == from {
						x.Place = "Reserved"
						v.Feed.Lots = append(v.Feed.Lots, other)
					}
				}
				return
			}
		}
	}
}
func (w *World) dropInputs(v *Vehicle) {
	move := v.Feed
	move.Delivered = w.Time
	for _, id := range move.Lots {
		lot := w.loadLot(id)
		lot.Place = v.Destination
		lot.Arrive = w.Time
	}
	j := &w.Market.Jobs[w.loadLot(v.Lot).Claim-1]
	for i := range j.Operations {
		op := &j.Operations[i]
		if op.Station == move.To && op.End == 0 {
			op.Moves = append(op.Moves, move)
			break
		}
	}
	v.Feed = FeedMove{}
}
func (w *World) supplied(op *Operation) bool {
	for _, id := range op.Inputs {
		if w.Market.Lots[id-1].Place != "Input · "+op.Station {
			return false
		}
	}
	return len(op.Inputs) > 0
}

// A staging slot belongs to the assigned operation. Never redirect its
// materials when automation or removal changes the set of available units.
func (w *World) staging() map[string]*Operation {
	result := map[string]*Operation{}
	for i := range w.Market.Jobs {
		j := &w.Market.Jobs[i]
		if j.Ready > 0 || j.Cancelled {
			continue
		}
		for k := range j.Operations {
			op := &j.Operations[k]
			if op.Station != "" && op.End == 0 {
				result[op.Station] = op
			}
		}
	}
	return result
}

// One finished piece can occupy a machine's output port. A reservation
// leaves it physically there until the driver finishes loading. Rebuild
// from lot ownership so older saves with multiple pieces drain safely.
func (w *World) syncOutputs() {
	for i := range w.Site.Layout {
		w.Site.Layout[i].OutputLot = 0
	}
	for _, j := range w.Market.Jobs {
		if j.Depart > 0 || j.Cancelled {
			continue
		}
		for k, op := range j.Operations {
			if op.Output == 0 || op.Putaway.Delivered > 0 {
				continue
			}
			place := w.Market.Lots[op.Output-1].Place
			if availableLot(place) || place == "Reserved" && !(j.StoredAt > 0 && k == len(j.Operations)-1) {
				if a := w.Site.asset(j.station(k)); a != nil && a.OutputLot == 0 {
					a.OutputLot = op.Output
				}
			}
		}
	}
	for i := 10; i < len(w.People); i++ {
		p := &w.People[i]
		if p.Duty == "Output awaiting pickup" {
			if a := w.Site.asset(p.Role); a != nil && a.OutputLot == 0 {
				p.Duty = "Available"
			}
		}
	}
}

// A single powered overhead shuttle follows the aisle. It must travel
// empty to its next pickup, and cannot take a second load en route.
func (w *World) transfer() {
	s := w.Site
	v := &s.Transfer
	if !s.BeltPowered {
		if v.Lot != 0 && v.Due >= w.Time {
			v.Due++
		}
		return
	}
	if v.Kind == "" {
		a := s.asset("Transfer belt")
		if a == nil {
			return
		}
		*v = Vehicle{Kind: a.Kind, At: a.Port, Capacity: 1, Stage: "Idle"}
	}
	if v.Lot != 0 && v.Due <= w.Time {
		w.drive(v)
	}
	if v.Lot == 0 && !slices.Contains(w.Portfolio.Retiring, v.Kind) {
		w.feed(v, 0)
	}
}

func (w *World) dockUsed() int {
	n := 0
	for _, j := range w.Market.Jobs {
		if j.Loaded > 0 && j.Depart == 0 {
			n += j.Slots
		}
	}
	for _, v := range w.Site.Fleet {
		if v.Lot != 0 && v.Destination == "Carrier staging" {
			n += w.Market.Jobs[w.loadLot(v.Lot).Claim-1].Slots
		}
	}
	return n
}
func (w *World) carryingCost(t int) {
	var slots int
	for _, j := range w.Market.Jobs {
		if j.Ready > 0 && j.Ready < t && j.Depart == 0 {
			slots += j.Slots
		}
	}
	if slots > 0 {
		w.pay("Finished storage", -int64(slots))
	}
}
