package plant

// Preserve the original main-aisle locks in older saves. Additional rows
// have separate reservations, even where their columns line up.
type LaneLocks struct{ Pad, Elbow [76]int }

func (f *Industry) locks(z int) (*[76]int, *[76]int) {
	if z == 4 {
		return &f.PadUntil, &f.ElbowUntil
	}
	if f.BranchLocks == nil {
		f.BranchLocks = map[int]*LaneLocks{}
	}
	if f.BranchLocks[z] == nil {
		f.BranchLocks[z] = &LaneLocks{}
	}
	return &f.BranchLocks[z].Pad, &f.BranchLocks[z].Elbow
}

// A renderer may see several seconds between snapshots. Keep recent
// adjacent legs so it can follow turns without cutting across work cells.
type TravelLeg struct {
	Worker, Start, End int
	From, To           Point
	Vehicle            string `json:",omitempty"`
	Lane               int    `json:",omitempty"`
}

func (w *World) recordTravel(leg TravelLeg) {
	n := 0
	for n < len(w.travel) && w.travel[n].End < w.Time-24 {
		n++
	}
	if n > 0 {
		w.travel = w.travel[:copy(w.travel, w.travel[n:])]
	}
	w.travel = append(w.travel, leg)
}

// Resolve each move against current positions in stable fleet order.
// A pending lane change occupies both lanes at the current coordinate.
// Six seconds buys lateral clearance only, never permission to drive
// through a parked vehicle. Recheck the next cell after changing lanes.
func (w *World) clearLane(v *Vehicle, next Point) bool {
	if f := w.Factory; f != nil {
		_, elbow := f.locks(next.Z)
		if elbow[next.X] > w.Time || next == (Point{7, 4}) && w.Time%3600 < 45 {
			v.Wait++
			v.Due = w.Time + 1
			v.Reason = "Turn clearance or crossing closure"
			return false
		}
	}
	if v.Yielded {
		v.Yielded = false
		v.Lane = 1 - v.Lane
		v.SlowPass = true
		v.Due = w.Time + 2
		v.Reason = "Completing pass"
		return false
	}
	for i := range w.Site.Fleet {
		other := &w.Site.Fleet[i]
		if other == v || other.At != next {
			continue
		}
		if other.Lane != v.Lane && !other.Yielded {
			// Separate lanes prevent overlap. Pass an active load at low
			// speed, once per segment, including after waiting at the crossing.
			if !v.SlowPass && other.Lot != 0 {
				v.Reason = "Slow past " + other.Kind
				v.SlowPass = true
				v.Due = w.Time + 6
				v.PassingSeconds += 6
				v.Wait += 6
				return false
			}
			continue
		}
		v.Reason = "Yield to " + other.Kind
		if other.Yielded || w.Site.Crossing.Lanes < 2 {
			v.Wait++
			v.Due = w.Time + 1
			return false
		}
		for k := range w.Site.Fleet {
			if x := &w.Site.Fleet[k]; x != v && x.At == v.At {
				v.Wait++
				v.Due = w.Time + 1
				return false
			}
		}
		v.Yielded = true
		v.Entering = false
		v.PassingSeconds += 6
		v.Wait += 6
		v.Due = w.Time + 6
		return false
	}
	return true
}

// Pedestrians use marked, opposing footpaths separate from the vehicle
// lanes. Each walking leg locks its directional segment. Waiting and
// working positions are recessed at the ports.
func (w *World) startWalk(p *Person, next Point, seconds int) bool {
	start := Point{p.X / 2, p.Z / 2}
	free := true
	for i := range w.People {
		q := &w.People[i]
		if q != p && q.Walking && q.WalkTo == next && q.X/2 == start.X && q.Z/2 == start.Z {
			free = false
			break
		}
	}
	crossing := next == (Point{7, 4})
	c := &w.Site.Crossing
	if crossing && (c.Free[0] > w.Time || c.Free[1] > w.Time) {
		free = false
	}
	if f := w.Factory; f != nil && free {
		pad, elbow := f.locks(next.Z)
		if pad[next.X] > w.Time || elbow[next.X] > w.Time {
			f.PadWait++
			free = false
		} else {
			pad[next.X] = w.Time + seconds + 1
		}
	}
	if !free {
		p.Duty = "Waiting for aisle"
		p.NextWalk = w.Time + 1
		p.TrafficWait++
		return false
	}
	w.recordTravel(TravelLeg{Worker: p.ID, Start: w.Time, End: w.Time + seconds, From: start, To: next})
	p.Walking = true
	p.WalkTo = next
	p.Duty = "Walk to station"
	p.NextWalk = w.Time + seconds
	if crossing {
		c.WalkUntil = max(c.WalkUntil, p.NextWalk)
	}
	return true
}

// Extend the claims as well as the trips during a closed shift.
func (w *World) pauseTransit() {
	// A break cannot finish a partly loaded cart or an installation.
	if w.Mode == "Workshop" && (w.OffShift || w.onBreak(6)) {
		c := &w.Site.Crossing
		if c.WalkUntil >= w.Time {
			c.WalkUntil++
		}
		for i := range c.Free {
			if c.Free[i] >= w.Time {
				c.Free[i]++
			}
		}
		if w.Site.Finish >= w.Time {
			w.Site.Finish++
		}
		if w.Site.NextWork >= w.Time {
			w.Site.NextWork++
		}
		if v := &w.Site.Transfer; v.Lot != 0 && v.Due >= w.Time {
			v.Due++
		}
		for i := range w.Site.Fleet {
			v := &w.Site.Fleet[i]
			if v.Lot != 0 && v.Due >= w.Time {
				v.Due++
			}
		}
		for i := range w.People {
			p := &w.People[i]
			if p.Walking && p.NextWalk >= w.Time {
				p.NextWalk++
				for k := len(w.travel) - 1; k >= 0; k-- {
					leg := &w.travel[k]
					if leg.Worker == p.ID {
						leg.Start++
						leg.End++
						break
					}
				}
			}
		}
	}

}
