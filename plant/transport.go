package plant

import "slices"

type Crossing struct {
	WalkUntil int `json:",omitempty"`
	Lanes     int
	Free      [2]int
}

func (c *Crossing) Reserve(now, duration int) int {
	lane := 0
	if c.Lanes == 2 && c.Free[1] < c.Free[0] {
		lane = 1
	}
	c.Free[lane] = max(now, c.Free[lane]) + duration
	return c.Free[lane]
}

type Vehicle struct {
	Motion                           []TravelLeg `json:",omitempty"`
	Heading, Bend                    Point       `json:",omitzero"`
	Reverse                          bool        `json:",omitempty"`
	Previous                         Point       `json:",omitzero"`
	Moved                            int         `json:",omitempty"`
	VerticalPickup, VerticalDrop     bool        `json:",omitempty"`
	SlowPass                         bool        `json:",omitempty"`
	Lane                             int         `json:",omitempty"`
	Yielded                          bool        `json:",omitempty"`
	PassingSeconds                   int         `json:",omitempty"`
	Feed                             FeedMove    `json:",omitzero"`
	Entering                         bool
	Kind, Stage, Destination, Reason string
	At, Origin, End                  Point
	Path                             []Point
	Lot, Due, Trips, Wait, Capacity  int
}

func (w *World) loadLot(id int) *Lot {
	if w.Line != nil {
		return &w.Line.Lots[id-1]
	}
	return &w.Market.Lots[id-1]
}
func (w *World) book(v *Vehicle, id int, from, to, destination string) bool {
	s := w.Site
	lot := w.loadLot(id)
	a, b := s.asset(from), s.asset(to)
	if a == nil || b == nil || lot.Qty > v.Capacity {
		return false
	}
	path := s.path("Aisle", v.At, a.Port, true)
	if len(path) == 0 || len(s.path("Aisle", a.Port, b.Port, true)) == 0 {
		v.Reason = "Disconnected"
		return false
	}
	v.VerticalPickup, v.VerticalDrop = a.Turn%2 == 1, b.Turn%2 == 1
	v.Origin = a.Port
	v.End = b.Port
	v.Path = path[1:]
	v.Lot = id
	v.Destination = destination
	v.Stage = "Approach"
	v.Due = w.Time + 2
	if w.mobile(v) && len(v.Path) > 0 {
		v.Due = w.Time + 1
	}
	lot.Place = "Reserved"
	return true
}
func (w *World) transport() {
	s := w.Site
	if len(s.Fleet) == 0 {
		s.Fleet = []Vehicle{{Kind: "Cart", At: s.asset("Cart").Port, Capacity: 1}, {Kind: "Forklift", At: s.asset("Forklift").Port, Capacity: 12}}
	}
	for i := range s.Fleet {
		v := &s.Fleet[i]
		p := &w.People[6+i]
		if v.Lot > 0 && v.Due <= w.Time {
			w.drive(v)
		}
		if v.Lot == 0 {
			w.assignMove(v)
		}
		p.X = 2*v.At.X + 1
		p.Z = 2*v.At.Z + 1
		p.Duty = v.Kind + " · " + v.Stage
	}
}
func (w *World) drive(v *Vehicle) {
	lot := w.loadLot(v.Lot)
	v.Reason = ""
	if len(v.Path) > 0 {
		next := v.Path[0]
		if !w.Site.link(v.At, next) {
			v.Reason = "Disconnected"
			v.Wait++
			return
		}
		arriving := len(v.Motion) > 0
		if w.mobile(v) && !arriving && !w.clearLane(v, next) {
			return
		}
		if !arriving && v.Kind != "Transfer belt" && next == (Point{7, 4}) && !v.Entering {
			if len(v.Path) > 1 && w.Site.Crossing.Lanes == 1 {
				for _, other := range w.Site.Fleet {
					if other.Kind == v.Kind || other.At != v.Path[1] || other.Lot == 0 {
						continue
					}
					if v.Stage == "Travel" && other.Stage == "Travel" && len(other.Path) > 0 && other.Path[0] == next {
						w.Site.Jam = "Circular wait · add a passing lane"
						v.Reason = w.Site.Jam
						v.Wait++
						return
					}
				}
			}
			if len(v.Path) > 1 && v.Path[1] == v.At {
				w.Site.Jam = "Circular wait · no exit"
				return
			}
			c := &w.Site.Crossing
			var end int
			if w.Mode == "Workshop" {
				end = max(w.Time, c.Free[v.Lane], c.WalkUntil) + 20
				c.Free[v.Lane] = end
			} else {
				end = c.Reserve(w.Time, 20)
			}
			v.Wait += end - w.Time - 20
			v.Due = end
			v.Entering = true
			w.Site.Jam = ""
			if end-w.Time > 20 {
				v.Reason = "Queued at crossing"
			} else {
				v.Reason = "Crossing"
			}
			return
		}
		if w.mobile(v) {
			if !arriving {
				w.depart(v)
				return
			}
			leg := v.Motion[0]
			w.recordTravel(leg)
			v.Heading = delta(v.At, next)
			v.Bend = leg.Out
			v.Reverse = leg.Reverse
			v.Motion = v.Motion[1:]
		}
		v.Yielded = false
		v.SlowPass = false
		v.Entering = false
		if w.Mode == "Workshop" && !w.mobile(v) {
			w.recordTravel(TravelLeg{Vehicle: v.Kind, Lane: v.Lane, From: v.At, To: v.Path[0], Start: w.Time - 1, End: w.Time})
		}
		v.Moved = w.Time
		v.Previous = v.At
		v.At = v.Path[0]
		v.Path = v.Path[1:]
		if len(v.Path) > 0 {
			if len(v.Motion) > 0 {
				v.Due = v.Motion[0].End
				return
			}
			if w.mobile(v) {
				w.drive(v)
				return
			}
			v.Due = w.Time + 2
			return
		}
	}
	if f := w.Factory; f != nil && v.Kind != "Transfer belt" && (v.Stage == "Approach" || v.Stage == "Travel") {
		// Swing into a recessed load bay. The forklift's tail sweeps the adjacent port.
		sweep := [3]Point{v.At}
		n := 1
		if v.Kind == "Forklift" {
			step := Point{1, 0}
			if v.Stage == "Approach" && v.VerticalPickup || v.Stage == "Travel" && v.VerticalDrop {
				step = Point{0, 1}
			}
			for _, p := range []Point{v.At.plus(step), v.At.plus(Point{-step.X, -step.Z})} {
				if p.inside() {
					sweep[n] = p
					n++
				}
			}
		}
		for _, p := range sweep[:n] {
			pad, elbow := f.locks(p.Z)
			for i := range w.Site.Fleet {
				other := &w.Site.Fleet[i]
				if other != v && other.claims(p) {
					v.Wait++
					v.Due = w.Time + 1
					v.Reason = "Bay approach occupied"
					return
				}
			}
			if elbow[p.X] > w.Time || pad[p.X] > w.Time {
				v.Wait++
				v.Due = w.Time + 1
				v.Reason = "Bay occupied"
				return
			}
		}
		for _, p := range sweep[:n] {
			_, elbow := f.locks(p.Z)
			elbow[p.X] = w.Time + 6
		}
		f.Turns++
	}
	switch v.Stage {
	case "Approach":
		v.Stage = "Load"
		v.Due = w.Time + 10
		if w.Factory != nil && v.Kind != "Transfer belt" {
			driver := 6
			if v.Kind == "Forklift" {
				driver = 7
			}
			v.Due = w.Time + 6 + w.People[driver].handlingSeconds(10)
		}
	case "Load":
		path := w.Site.loadedPath(v, v.At, v.End)
		if w.Portfolio != nil && v.Destination == "Carrier staging" && w.Market.Jobs[lot.Claim-1].GoodsBin == "" {
			via := w.Site.asset("Finished")
			if via == nil {
				return
			}
			first := w.Site.loadedPath(v, v.At, via.Port)
			second := w.Site.loadedPath(v, via.Port, v.End)
			if len(first) > 0 && len(second) > 0 {
				path = append(first, second[1:]...)
			} else {
				path = nil
			}
		}
		if len(path) == 0 {
			v.Reason = "Disconnected"
			return
		}
		if v.Destination == "Carrier staging" && w.Portfolio != nil {
			if j := &w.Market.Jobs[lot.Claim-1]; j.GoodsBin != "" {
				j.RetrievedAt = w.Time
			}
		}
		v.Stage = "Travel"
		lot.Place = v.Kind
		if w.Mode == "Workshop" && v.Destination == "Store" {
			for k := range w.Market.Lots {
				l := &w.Market.Lots[k]
				if l.Place == "Pallet" && l.Claim == lot.Claim {
					l.Place = v.Kind
				}
			}
			w.Site.Bay = w.receivingOccupancy(w.Time / 60)
		}
		if v.Feed.To != "" {
			v.Feed.Loaded = w.Time
			j := &w.Market.Jobs[lot.Claim-1]
			for i := range j.Operations {
				op := &j.Operations[i]
				if op.Putaway.Delivered > 0 && op.Lifted == 0 && slices.Contains(v.Feed.Lots, op.Output) {
					op.Lifted = w.Time
				}
			}
			for _, id := range v.Feed.Lots {
				w.loadLot(id).Place = v.Kind
			}
		}
		if w.Mode == "Workshop" {
			w.spillTransfer(v, false)
		}
		if w.Mode == "Workshop" && len(lot.Sources) > 0 {
			w.syncOutputs()
		}
		v.Path = path[1:]
		v.Due = w.Time + 2
		if w.mobile(v) && len(v.Path) > 0 {
			v.Due = w.Time + 1
		}
	case "Travel":
		v.Stage = "Unload"
		v.Due = w.Time + 10
		if w.Factory != nil && v.Kind != "Transfer belt" {
			driver := 6
			if v.Kind == "Forklift" {
				driver = 7
			}
			v.Due = w.Time + 6 + w.People[driver].handlingSeconds(10)
		}
	case "Unload":
		if v.Destination == "Belt" {
			if w.Site.Belt.Slots[0] != 0 {
				v.Reason = "Belt full"
				return
			}
			w.Site.Belt.Slots[0] = lot.ID
		}
		if w.Portfolio != nil {
			if v.Destination == "Buffered" || v.Destination == "Inspection" || v.Destination == "Quarantine" {
				w.finishPutaway(v)
			} else if v.Feed.To != "" {
				w.dropInputs(v)
			} else if v.Destination == "Warehoused" {
				w.Market.Jobs[lot.Claim-1].StoredAt = w.Time
			} else if v.Destination == "Carrier staging" {
				j := &w.Market.Jobs[lot.Claim-1]
				j.Loaded = (w.Time + 59) / 60
				if w.Mode == "Workshop" {
					w.pay("Outbound handling", -50*int64(j.Slots))
				}
			} else {
				for i := range w.Market.Lots {
					l := &w.Market.Lots[i]
					if l.Claim == lot.Claim && (l.Place == "Pallet" || (l.Place == v.Kind && v.Destination == "Store" && w.Mode == "Workshop")) {
						l.Place = "Store"
					}
				}
			}
		}
		lot.Place = v.Destination
		w.verifyStore(v, lot)
		if w.Mode == "Workshop" {
			w.spillTransfer(v, true)
		}
		lot.Arrive = w.Time
		if lot.Place == "Finished" {
			w.Line.ReadyTimes = append(w.Line.ReadyTimes, w.Time/60)
		}
		if lot.Place == "Loaded" {
			w.Line.Ready++
		}
		v.Stage = "Idle"
		v.Trips++
		v.Lot = 0
	}
}

func (w *World) assignMove(v *Vehicle) {
	l := w.Line
	s := w.Site
	for i := 3; i >= 0; i-- {
		c := &l.Cells[i]
		if c.BlockedLot == 0 {
			continue
		}
		to := "Finished"
		dest := "Finished"
		if i < 3 && s.draining(i+1) {
			continue
		}
		if i < 3 {
			to = equipment[i+1]
			dest = "Queue"
		}
		if i == 0 && s.Belt.Live && !s.Belt.Drain {
			if s.Belt.Slots[0] != 0 {
				continue
			}
			to = "Saw"
			dest = "Belt"
		}
		if l.space(route[i+1]) && w.book(v, c.BlockedLot, c.Name, to, dest) {
			c.BlockedLot = 0
			return
		}
	}
	for _, lot := range l.Lots {
		if lot.Place == "Finished" && w.book(v, lot.ID, "Finished", "Shipping", "Loaded") {
			return
		}
	}
	// Keep at most one assembly kit waiting or in transit.
	for _, item := range inputs[1:] {
		if w.queued(item) > 0 || l.stock(item) == 0 || l.Released == 0 {
			continue
		}
		id := l.issue(item, "Stores")
		if w.book(v, id, "Raw", "Assembly", "Kit") {
			s.Stored--
			return
		}
	}
	if !s.draining(0) && l.Released < l.Accepted && w.queued("Blank") < 2 && l.stock("Blank") > 0 {
		id := l.issue("Blank", "Stores")
		if w.book(v, id, "Raw", "Saw", "Queue") {
			l.Released++
			s.Stored--
		}
	}
	if v.Reason == "Disconnected" {
		s.Jam = "No connected exit · verify aisle direction"
	}
}
func (w *World) queued(item string) int {
	n := 0
	for _, lot := range w.Line.Lots {
		if lot.Item == item {
			switch lot.Place {
			case "Kit", "Queue", "Cart", "Forklift", "Reserved":
				n++
			}
		}
	}
	return n
}
