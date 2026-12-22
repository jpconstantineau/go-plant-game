package plant

import "strings"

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
			return j.station(i)
		}
	}
	return "Raw"
}
func (w *World) feed(v *Vehicle, driver int) {
	m := w.Market
	for ji := range m.Jobs {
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
				if !w.book(v, id, from, op.Station, "Input · "+op.Station) {
					continue
				}
				v.Feed = FeedMove{From: from, To: op.Station, Vehicle: v.Kind, Driver: driver, Booked: w.Time, Lots: []int{id}}
				for _, other := range op.Inputs {
					x := &m.Lots[other-1]
					if len(v.Feed.Lots) < v.Capacity && availableLot(x.Place) && j.source(other) == from {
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
