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
	In, Out                            Point `json:",omitzero"`
	Accelerate, Brake, Reverse, Loaded bool  `json:",omitempty"`
	Worker, Start, End                 int
	From, To                           Point
	Vehicle                            string `json:",omitempty"`
	Lane                               int    `json:",omitempty"`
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
	if reason := w.obstruction(v, v.At, next, v.Path[1:]); reason != "" {
		v.Wait++
		v.Reason = reason
		v.Due = w.Time + 1
		return false
	}
	// A crossing occupied by a person is not clear for a vehicle movement,
	// even when the vehicle is in the other lane. A stopped vehicle leaves
	// the segregated pedestrian strip free for a person to pass or board.
	for _, p := range w.People {
		if !p.Walking {
			continue
		}
		from := Point{p.X / 2, p.Z / 2}
		if from == next || p.WalkTo == next || from == v.At || p.WalkTo == v.At {
			v.Wait++
			v.Due = w.Time + 1
			v.Reason = "Yield to pedestrian"
			return false
		}
	}
	if f := w.Factory; f != nil {
		_, elbow := f.locks(next.Z)
		if elbow[next.X] > w.Time || next == (Point{7, 4}) && w.Time%3600 < 45 {
			v.Wait++
			v.Due = w.Time + 1
			v.Reason = "Turn clearance or crossing closure"
			return false
		}
	}
	if !v.SlowPass && !v.Yielded {
		for _, a := range w.Site.Layout {
			if a.SpillQty > 0 && (a.Port == next || a.Port == v.At) {
				v.Reason = "Aisle narrowed · " + a.key()
				v.SlowPass = true
				v.Wait += 8
				v.Due = w.Time + 8
				if w.Factory != nil {
					w.Factory.NarrowWait += 8
				}
				return false
			}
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
		if other != v && other.Moved == w.Time && (next == other.Previous || v.At == other.At || v.At == other.Previous) {
			v.Wait++
			v.Due = w.Time + 1
			v.Reason = "Clear junction"
			return false
		}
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
		if other.Yielded || w.Site.Crossing.Lanes < 2 || w.Site.narrow(v.At) || w.Site.narrow(next) {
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
		if w.stopBefore(w.Time + 6) {
			v.Wait++
			v.Due = w.Time + 1
			v.Reason = "Park for driver change"
			return false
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

// A single marked walk strip crosses each tile. Claim the two junctions
// and their link until arrival. Waiting staff occupy separate edge posts.
func (w *World) startWalk(p *Person, next Point, seconds int) bool {
	start := Point{p.X / 2, p.Z / 2}
	free := w.Site.link(start, next)
	for i := range w.Site.Fleet {
		v := &w.Site.Fleet[i]
		if v.claims(start) || v.claims(next) {
			free = false
			break
		}
	}
	posts := 0
	for i := range w.People {
		q := &w.People[i]
		if q == p {
			continue
		}
		at := Point{q.X / 2, q.Z / 2}
		if !q.Walking && q.Post >= 0 && at == next {
			posts++
		}
		if q.Walking && (q.WalkTo == next || q.WalkTo == start || at == next || at == start) {
			free = false
			break
		}
	}
	if posts >= 6 && next != gate {
		free = false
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
	p.Post = 0
	p.Walking = true
	p.WalkTo = next
	p.Duty = "Walk to station"
	p.NextWalk = w.Time + seconds
	if crossing {
		c.WalkUntil = max(c.WalkUntil, p.NextWalk)
	}
	return true
}

// Revalidate cached steps, including after construction and save recovery.
// Only face-adjacent live floor links inside the envelope can carry traffic.
func (s *Site) link(from, to Point) bool {
	if !from.inside() || !to.inside() {
		return false
	}
	dx, dz := from.X-to.X, from.Z-to.Z
	if dx*dx+dz*dz != 1 {
		return false
	}
	first, last := false, false
	for _, a := range s.Layout {
		if a.Kind == "Services" {
			continue
		}
		if a.Kind == "Aisle" {
			if a.State == "Live" {
				if a.Point == from {
					first = a.Turn == 0 || from.plus(directions[a.Turn]) == to
				}
				if a.Point == to {
					last = true
				}
			}
		} else if a.State != "Drained" && (a.contains(from) || a.contains(to)) {
			return false
		}
	}
	return first && last
}

// Two separated vehicle tracks leave a third strip for walking. Six
// edge positions are for work or waiting, one corner stays clear for a
// floor pallet. The gate also serves an off-floor waiting room.
func (w *World) positionPosts() {
	for i := range w.People {
		p := &w.People[i]
		if p.Walking {
			p.Post = 0
			continue
		}
		if i >= 6 && i < 8 && len(w.Site.Fleet) > i-6 {
			v := w.Site.Fleet[i-6]
			if v.At == (Point{p.X / 2, p.Z / 2}) && p.Role == v.Kind+" driver" {
				p.Post = -1
				continue
			}
		}
		if i == 0 || i >= 3 && i <= 5 || i == 9 || w.Factory != nil && (i == engineer || i == expediter) {
			p.Post = -2
			continue
		}
		// A home position at the entrance does not reserve a work bay.
		// Leave receiving and first-aisle stations accessible to working staff.
		if p.X == 1 && p.Z == 9 && w.Factory != nil {
			f := w.Factory
			if i == setter && f.Setter == "" || i == releaseInspector && f.ReleaseJob == 0 ||
				(i == 2 || i == electrician) && w.technicianPost() == nil || i == 1 && w.Site.Reserved == 0 ||
				p.Role == "Workshop relief" && p.MentorID == 0 {
				p.Post = -3
				continue
			}
		}
		if p.Post > 0 {
			continue
		}
		var used [7]bool
		for j := range w.People {
			q := &w.People[j]
			if q.X == p.X && q.Z == p.Z && q.Post > 0 {
				used[q.Post] = true
			}
		}
		p.Post = -3
		for n := 1; n <= 6; n++ {
			if !used[n] {
				p.Post = n
				break
			}
		}
	}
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
				for j := range v.Motion {
					v.Motion[j].Start++
					v.Motion[j].End++
				}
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
