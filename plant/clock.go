package plant

import (
	"errors"
	"maps"
	"slices"
	"time"
)

type Action struct {
	Turn, Length    int
	Narrow, Widen   bool
	Manual          bool
	Tool            string
	X, Z            int
	ID, Kind        string
	Revision, Value int
}

func (s *Session) snapshot() View {
	v := s.view
	if v.World.Factory != nil {
		s.view.World.projectHall(&v)
	}
	if v.World.Factory != nil {
		f := *v.World.Factory
		f.Other = slices.Clone(f.Other)
		f.Developed = slices.Clone(f.Developed)
		f.Dies = maps.Clone(f.Dies)
		f.BranchLocks = maps.Clone(f.BranchLocks)
		for row, locks := range f.BranchLocks {
			c := *locks
			f.BranchLocks[row] = &c
		}
		f.ToolLife = maps.Clone(f.ToolLife)
		v.World.Factory = &f
	}
	v.Travel = slices.Clone(v.World.travel)
	if v.World.Site != nil {
		for _, truck := range v.World.Site.Fleet {
			v.Travel = append(v.Travel, truck.Motion...)
		}
	}
	v.World.travel = nil
	v.Report = v.World.Report()
	if v.World.Mode == "Workshop" {
		v.Machines = v.World.machineOffers()
		v.Inquiries = v.World.requests(v.World.Time / 60)
	}
	if v.World.Mode == "Portfolio" && v.World.Market != nil {
		v.Outlook = v.World.outlook(v.World.Time / 60)
	}
	if v.World.Attempt != nil {
		c := *v.World.Attempt
		v.World.Attempt = &c
	}
	if v.World.Portfolio != nil {
		p := *v.World.Portfolio
		p.Serial = maps.Clone(p.Serial)
		p.Tools = slices.Clone(p.Tools)
		p.Selected = slices.Clone(p.Selected)
		p.Retiring = slices.Clone(p.Retiring)
		v.World.Portfolio = &p
	}
	if v.World.Market != nil {
		v.World.Market = v.World.Market.clone()
	}
	if v.World.Line != nil {
		v.World.Line = v.World.Line.clone()
	}
	if v.World.Site != nil {
		v.World.Site = v.World.Site.clone()
	}
	v.World.Events = slices.Clone(v.World.Events)
	v.World.People = slices.Clone(v.World.People)
	return v
}
func (s *Session) Snapshot() View { s.mu.Lock(); defer s.mu.Unlock(); return s.snapshot() }
func (s *Session) Apply(a Action) (View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := &s.view.World
	if s.db == nil || a.ID != w.ID || a.Revision != w.Revision {
		return View{}, errors.New("outdated action, refresh the plant")
	}
	if w.Mode == "Workshop" && !slices.Contains([]string{"Build", "Demolish", "ViewHall", "Lease", "Replicate", "Speed", "Advance"}, a.Kind) {
		return View{}, errors.New("the workshop crew runs operations")
	}
	if c := w.Attempt; c != nil {
		if c.Scored && !c.Free {
			return View{}, errors.New("recorded attempt · save a copy to continue")
		}
		if !slices.Contains([]string{"Strategy", "NextShift", "Advance", "Speed", "Break"}, a.Kind) {
			return View{}, errors.New("fixed challenge fleet, grants and equipment")
		}
	}
	switch a.Kind {
	case "Lease", "Replicate":
		if err := w.replicate(a.Kind == "Replicate"); err != nil {
			return View{}, err
		}
	case "ViewHall":
		if w.Factory == nil || a.Value < 0 || a.Value > len(w.Halls) {
			return View{}, errors.New("unknown hall")
		}
		w.Focus = a.Value
	case "Demolish":
		if w.Mode != "Workshop" {
			return View{}, errors.New("requires a workshop")
		}
		if err := w.hall(w.Focus).requestRemoval(a.Tool); err != nil {
			return View{}, err
		}
	case "Build":
		if w.Mode != "Workshop" {
			return View{}, errors.New("requires a workshop")
		}
		if err := w.hall(w.Focus).buildWorkshop(a); err != nil {
			return View{}, err
		}
	case "Closure":
		if w.Mode != "Works" {
			return View{}, errors.New("no audit hall")
		}
		w.AisleClosed = a.Value == 1
	case "Strategy":
		if w.Attempt == nil || a.Value < 0 || a.Value > 2 {
			return View{}, errors.New("invalid rescue strategy")
		}
		w.Attempt.Strategy = a.Value
	case "NextShift":
		if w.Attempt == nil || s.view.Speed != 0 || s.view.SaveError != "" {
			return View{}, errors.New("pause and save before advancing a shift")
		}
		w.Revision++
		w.decide()
		end := (w.Time/86400)*86400 + 28800
		if end <= w.Time {
			end += 86400
		}
		for w.Time < end {
			w.step()
		}
		if err := s.save(); err != nil {
			return View{}, err
		}
		return s.snapshot(), nil
	case "Terms":
		if w.Mode != "Order42" || w.Time != 0 || a.Value < 0 || a.Value > 2 {
			return View{}, errors.New("invalid order terms")
		}
		w.Market.Trial.Terms = a.Value
		w.Market.Orders[0].Whole = a.Value == 2
	case "TripPolicy":
		if w.Mode != "Trip" || w.Time != 0 || a.Value < 0 || a.Value > 4 {
			return View{}, errors.New("trip already planned")
		}
		w.Market.Trial.TripPolicy = a.Value
	case "FIFO", "Relief", "CartDelay":
		if w.Mode != "Priority" || a.Value < 0 || a.Value > 2 {
			return View{}, errors.New("invalid transport policy")
		}
		p := &w.Market.Trial
		switch a.Kind {
		case "FIFO":
			p.FIFO = a.Value == 1
		case "Relief":
			p.Relief = a.Value
		case "CartDelay":
			p.Delay = a.Value
		}
	case "Vendor":
		if w.Market == nil {
			return View{}, errors.New("no supply policy")
		}
		w.Market.Project.Vendor = a.Value == 1
	case "Growth", "Withdraw", "Exposure":
		if w.Market == nil || a.Value < 0 {
			return View{}, errors.New("no project")
		}
		p := &w.Market.Project
		if a.Kind == "Growth" {
			p.Allow = a.Value
			p.Revision++
		} else if a.Kind == "Exposure" {
			p.Cap = int64(a.Value) * 100
			p.Revision++
		} else {
			if p.Protected {
				return View{}, errors.New("installation backs an accepted promise")
			}
			p.Funded = false
		}
	case "Pack", "Delay", "Reserve", "Express":
		if w.Market == nil || a.Value < 0 || a.Value > 48 {
			return View{}, errors.New("invalid purchase policy")
		}
		b := &w.Market.Buyer
		switch a.Kind {
		case "Pack":
			b.Pack = max(2, a.Value)
		case "Delay":
			b.Delays = min(2, a.Value)
			b.Delay = a.Value > 0
		case "Reserve":
			b.Reserve = a.Value
		case "Express":
			b.Express = a.Value == 1
		}
	case "Missing":
		if w.Market == nil {
			return View{}, errors.New("no contract")
		}
		w.Market.Missing = a.Value == 1
	case "Kit", "Stock", "WIP":
		if w.Market == nil || a.Value < 0 || a.Value > 20 {
			return View{}, errors.New("invalid line policy")
		}
		switch a.Kind {
		case "Kit":
			w.Market.Kit = a.Value == 1
		case "Stock":
			w.Market.Stock = a.Value
		case "WIP":
			w.Market.Limit = a.Value
		}
	case "NextChange":
		if w.Mode != "Portfolio" || s.view.Speed != 0 || s.view.SaveError != "" {
			return View{}, errors.New("pause a saved product plant first")
		}
		w.Revision++
		w.decide()
		start := w.OffShift
		// One shift boundary is always within 16 hours. Bound damaged event queues too.
		end := w.Time + 57600
		for w.Time < end {
			w.step()
			if w.OffShift != start || w.orderChanged() {
				break
			}
			if w.Time-s.lastSave >= 900 {
				if err := s.save(); err != nil {
					return View{}, err
				}
			}
		}
		if err := s.save(); err != nil {
			return View{}, err
		}
		return s.snapshot(), nil
	case "Advance":
		if s.view.Speed != 0 || s.view.SaveError != "" || a.Value <= w.Time || a.Value > w.Time+7200 {
			return View{}, errors.New("pause and choose a future time within two hours")
		}
		w.Revision++
		w.decide()
		for w.Time < a.Value {
			w.step()
			if w.Attempt != nil && w.Attempt.Scored && !w.Attempt.Free {
				break
			}
			if w.Time-s.lastSave >= 900 {
				if err := s.save(); err != nil {
					return View{}, err
				}
			}
		}
		return s.snapshot(), nil
	case "Speed":
		if !slices.Contains([]int{0, 1, 10, 60}, a.Value) {
			return View{}, errors.New("invalid speed")
		}
		if a.Value != 0 && s.view.SaveError != "" {
			return View{}, errors.New("retry save before resuming")
		}
		s.view.Speed = a.Value
		if w.Mode == "Workshop" {
			w.WorkshopSpeed = a.Value
		}
	case "Break":
		if a.Value != 15 && a.Value != 30 {
			return View{}, errors.New("invalid break")
		}
		w.PendingBreak = a.Value
	default:
		if w.Site == nil {
			return View{}, errors.New("unknown action")
		}
		if err := w.plan(a); err != nil {
			return View{}, err
		}
	}
	w.Revision++
	if s.view.Speed != 0 {
		w.decide()
	}
	return s.snapshot(), nil
}

func Suspend(s *Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.view.World.Mode != "Workshop" {
		s.view.Speed = 0
	}
	s.last = time.Time{}
}

func Tick(s *Session, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := s.last
	s.last = now
	if last.IsZero() || s.view.Speed == 0 {
		return
	}
	elapsed := now.Sub(last)
	if elapsed > 2*time.Second || elapsed < 0 {
		if s.view.World.Mode != "Workshop" {
			s.view.Speed = 0
		}
		return
	}
	advance := elapsed * time.Duration(s.view.Speed)
	if w := &s.view.World; w.Mode == "Workshop" && w.OffShift && s.view.Speed == 60 {
		// Compress idle nights, preserving each second, arrival and checkpoint.
		advance = min(advance*60, time.Duration(86400-w.Time%86400)*time.Second)
	}
	s.remainder += advance
	for s.remainder >= time.Second {
		s.remainder -= time.Second
		s.view.World.step()
		if c := s.view.World.Attempt; c != nil && c.Scored && !c.Free {
			s.view.Speed = 0
			s.save()
			return
		}
		if s.view.World.Time-s.lastSave >= 900 {
			if s.save() != nil {
				return
			}
		}
	}
}
func (w *World) step() {
	w.observe()
	if w.Mode == "Workshop" && !w.OffShift {
		for i := range w.Site.Layout {
			a := &w.Site.Layout[i]
			if a.SpillQty > 0 && w.Factory != nil {
				w.Factory.SpillSeconds++
			}
			if a.OutputLot != 0 {
				a.BlockedSeconds++
			}
		}
	}
	w.Time++
	w.pauseTransit()
	// Complete a promised leg even if the assignment disappears in transit.
	// The installer advances a separate construction itinerary in install().
	if w.Mode == "Workshop" && !w.OffShift {
		for i := range w.People {
			p := &w.People[i]
			if i != 1 && p.Walking && p.NextWalk <= w.Time && !w.onBreak(i) {
				p.X, p.Z = 2*p.WalkTo.X+1, 2*p.WalkTo.Z+1
				p.Walking = false
			}
		}
	}
	for i := range w.People {
		p := &w.People[i]
		if p.AbsentUntil < w.Time && p.Duty != "Off shift" && p.Duty != "Break" {
			p.Worked++
			if p.Finishing {
				p.Overtime++
			}
			p.Fatigue = min(18000, p.Fatigue+1)
		} else {
			p.Fatigue = max(0, p.Fatigue-10)
		}
	}
	if w.Site != nil && w.Time%60 == 0 {
		w.payroll()
	}
	w.Events.Resolve(w.Time, func(e Event) {
		if e.Phase == Availability {
			w.OffShift = !w.OffShift
			delay := 28800
			if w.OffShift {
				delay = 57600
			}
			if w.Factory != nil {
				delay = 57600
				if w.OffShift {
					delay = 28800
				}
			}
			w.Events.Schedule(Event{At: w.Time + delay, Phase: Availability})
		}
	})
	if w.Factory != nil && (w.Time%86400 == 28800 || w.Time%86400 == 0) {
		w.swapShift()
	}
	w.decide()
	w.schedule()
	w.results()
	if len(w.Halls) > 0 {
		w.advanceHalls()
	}
}
func (w *World) decide() {
	if w.Portfolio == nil && w.Market != nil && w.Time%60 == 0 {
		if w.Attempt != nil {
			w.rescueMinute(w.Time / 60)
		} else {
			w.trade()
		}
	}
	if w.Site != nil {
		w.manage()
	}
	if w.Site == nil && w.Line != nil {
		w.Line.sell(w.Time)
		w.procure()
		w.produce()
	}
	if w.PendingBreak != 0 {
		w.BreakMinutes = w.PendingBreak
		w.PendingBreak = 0
		w.schedule()
	}
}

// Index order is the stable staff identity order. Coordinates are metres.
func (w *World) schedule() {
	if w.Mode == "Workshop" {
		defer w.positionPosts()
	}
	for i := range w.People {
		p := &w.People[i]
		t := w.Time % 86400
		phase := t % 120
		if w.Mode == "Hall" {
			phase = (t + i*37) % 120
		}
		duty := "Inspect bay"
		if p.Finishing {
			duty = "Overtime · finish cycle"
		} else if w.OffShift {
			duty = "Off shift"
		} else if w.onBreak(i) {
			duty = "Break"
		} else if phase < 12 {
			duty = "Walk to station"
		} else if phase >= 60 && phase < 72 {
			duty = "Return to aisle"
		} else if phase >= 72 {
			duty = "Review schedule"
		}
		if w.Market != nil && w.Portfolio == nil {
			if w.Attempt != nil && (w.OffShift || w.onBreak(i)) {
				p.Duty = duty
			}
			continue
		}
		if p.Role == "Stock auditor" {
			if !w.OffShift && !w.onBreak(i) {
				col, row := i%10, i/10
				origin := 2 + col*11
				if p.X == 0 {
					p.X = origin
					p.Z = 18 + row
				}
				phase := (t + i*7) % 90
				goal := origin
				duty = "Count stock"
				if phase >= 45 {
					goal += 8
					duty = "Verify bin"
				}
				if w.AisleClosed && col == 9 {
					duty = "Waiting for aisle"
				} else if p.X != goal {
					duty = "Walk to bin"
					if p.NextWalk <= w.Time {
						p.NextWalk = w.Time + 1 + p.Fatigue/12000
						if p.X < goal {
							p.X++
						} else {
							p.X--
						}
					}
				}
			}
		} else if w.Site != nil && duty != "Break" && duty != "Off shift" {
			duty = p.Duty
			if duty == "" || duty == "Break" || duty == "Off shift" {
				duty = "Available"
				if i == 0 {
					duty = "Manage plant"
				}
			}
		} else if w.Line != nil && i > 0 && duty != "Break" && duty != "Off shift" {
			if i <= 4 {
				c := w.Line.Cells[i-1]
				duty = "Await work"
				if c.Active != 0 {
					duty = "Run " + c.Name
				} else if c.Reason != "" {
					duty = c.Reason
				}
			} else {
				duty = []string{"Review supply", "Check deliveries", "Review orders"}[i-5]
			}
		}
		if p.AbsentUntil > w.Time {
			duty = "Absent · delayed start"
		} else if p.AbsentUntil != 0 {
			p.AbsentUntil = 0
			duty = "Available"
		}
		if duty != p.Duty {
			p.Duty = duty
			p.Changes++
			p.History = p.History*1099511628211 + uint64(w.Time*31+p.ID)
			for _, c := range duty {
				p.History = p.History*33 + uint64(c)
			}
		}
		if w.Site != nil {
			if p.X == 0 {
				p.X = 1
				p.Z = 9
			}
			continue
		}
		p.X = 4 + i%25*4
		p.Z = 4 + i/25*3
		if w.Line != nil && i > 0 {
			p.X = 7 + (i-1)*6
			p.Z = 11
			if i > 4 {
				p.X = 4 + (i-5)*3
				p.Z = 15
			}
			continue
		}
		if w.Mode == "Hall" {
			p.X = 3 + i%8*14
			p.Z = 3 + i/8
		}
		if duty != "Off shift" && duty != "Break" {
			p.X += min(phase, 12) - min(max(phase-60, 0), 12)
		}
	}
}
