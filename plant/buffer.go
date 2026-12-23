package plant

import "slices"

// A rack takes two pieces. One additional intact batch may obstruct the
// adjacent aisle. Another delivery must wait until a carrier lifts it.
func (w *World) buffer(key string) int {
	used := 0
	for _, j := range w.Market.Jobs {
		for _, op := range j.Operations {
			if op.Putaway.To == key && op.Lifted == 0 {
				used += j.units()
			}
		}
	}
	return used
}
func (w *World) putAway(v *Vehicle, driver int) bool {
	for _, i := range w.queue() {
		j := &w.Market.Jobs[i]
		if j.Cancelled || j.Ready > 0 {
			continue
		}
		for k := range j.Operations {
			op := &j.Operations[k]
			if k == len(j.Operations)-1 || op.Output == 0 || op.Putaway.To != "" {
				continue
			}
			l := w.loadLot(op.Output)
			if !availableLot(l.Place) || l.Qty > v.Capacity {
				continue
			}
			var dest *Asset
			overflow := false
			for i := range w.Site.Layout {
				a := &w.Site.Layout[i]
				if a.Kind != "WIP rack" || a.State != "Live" {
					continue
				}
				if w.buffer(a.key())+l.Qty <= 2 {
					dest = a
					overflow = false
					break
				}
				if dest == nil && w.canSpill(a) {
					dest = a
					overflow = true
				}
			}
			if dest == nil {
				continue
			}
			if w.book(v, l.ID, op.Station, dest.key(), "Buffered") {
				if overflow {
					dest.SpillLot = l.ID
				}
				v.Feed = FeedMove{From: op.Station, To: dest.key(), Vehicle: v.Kind, Driver: driver, Booked: w.Time, Lots: []int{l.ID}}
				op.Putaway = v.Feed
				return true
			}
		}
	}
	return false
}
func (w *World) canSpill(a *Asset) bool {
	for _, b := range w.Site.Layout {
		if a.Port == b.Port && b.SpillLot != 0 {
			return false
		}
	}
	return true
}
func (w *World) finishPutaway(v *Vehicle) {
	move := v.Feed
	move.Delivered = w.Time
	j := &w.Market.Jobs[w.loadLot(v.Lot).Claim-1]
	if v.Destination == "Buffered" {
		for i := range j.Operations {
			op := &j.Operations[i]
			if op.Output == v.Lot {
				op.Putaway = move
				break
			}
		}
		v.Destination = "Output · " + move.To
	} else {
		j.Purchase.Stage = v.Destination
		for _, id := range move.Lots {
			l := w.loadLot(id)
			l.Place = v.Destination
			l.Arrive = w.Time / 60
		}
	}
	v.Feed = FeedMove{}
}

// The receiving desk and the vehicle door can be on opposite sides of a hall.
// A rejected kit makes the same trip back before the truck can return.
func (w *World) dockTrip(v *Vehicle) bool {
	for i := range w.Market.Jobs {
		j := &w.Market.Jobs[i]
		if j.Purchase == nil {
			continue
		}
		from, to, stage := "Truck dock", "Receiving", "Inspection"
		switch j.Purchase.Stage {
		case "At door":
		case "Rejected":
			from, to, stage = to, from, "Quarantine"
		default:
			continue
		}
		var ids []int
		n := 0
		for _, l := range w.Market.Lots {
			if l.Claim == j.ID && l.Place == j.Purchase.Stage {
				ids = append(ids, l.ID)
				n += l.Qty
			}
		}
		if n == 0 || n > v.Capacity || !w.book(v, ids[0], from, to, stage) {
			continue
		}
		for _, id := range ids {
			w.loadLot(id).Place = "Reserved"
		}
		v.Feed = FeedMove{From: from, To: to, Vehicle: v.Kind, Driver: 8, Booked: w.Time, Lots: ids}
		j.Purchase.Stage = "Dock transfer"
		return true
	}
	return false
}
func (s *Site) door() Point {
	if s.Greenfield {
		return s.asset("Truck dock").Port
	}
	return s.asset("Receiving").Port
}

// A reservation never puts a pallet on the floor. Only the completed
// unload does. Picking a split raw kit removes only the lifted portion.
func (w *World) spillTransfer(v *Vehicle, drop bool) {
	l := w.loadLot(v.Lot)
	for i := range w.Site.Layout {
		a := &w.Site.Layout[i]
		if a.SpillLot == 0 {
			continue
		}
		if drop {
			if a.SpillLot == l.ID && a.Port == v.At && a.SpillQty == 0 {
				a.SpillQty = l.Qty
				if a.Kind == "Raw" {
					a.SpillQty = w.Market.Jobs[l.Claim-1].Purchase.Parts
				}
				if a.Kind == "Finished" {
					a.SpillQty = w.Market.Jobs[l.Claim-1].Slots
				}
			}
			continue
		}
		if a.SpillQty == 0 || a.Port != v.At {
			continue
		}
		if a.Kind == "Raw" && w.loadLot(a.SpillLot).Claim == l.Claim && v.Feed.From == a.key() {
			for _, id := range v.Feed.Lots {
				a.SpillQty -= w.loadLot(id).Qty
			}
		} else if a.Kind == "Finished" && l.ID == a.SpillLot && v.Destination == "Carrier staging" {
			a.SpillQty = 0
		} else if a.Kind == "WIP rack" && slices.Contains(v.Feed.Lots, a.SpillLot) {
			a.SpillQty = 0
		}
		if a.SpillQty <= 0 {
			a.SpillQty = 0
			a.SpillLot = 0
		}
	}
}
