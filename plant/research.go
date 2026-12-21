package plant

import "errors"

type Research struct {
	Budget, Spent                   int64
	Effort, Focus, Remaining, Last  int
	Qualified, Requested, Installed bool
	Status                          string
}

func (w *World) researchPolicy(a Action) error {
	r := &w.Site.Lab
	switch a.Kind {
	case "Research":
		if a.Value < 0 || a.Value > 1000 {
			return errors.New("invalid research budget")
		}
		r.Budget = int64(a.Value) * 100
	case "Focus":
		if r.Effort > 0 || a.Value < 0 || a.Value > 1 {
			return errors.New("active project retains its scope")
		}
		r.Focus = a.Value
	case "Upgrade":
		if !r.Qualified || r.Installed {
			return errors.New("no new qualification")
		}
		r.Requested = true
	}
	return nil
}
func (w *World) research() {
	s := w.Site
	r := &s.Lab
	if w.Time == r.Last {
		return
	}
	r.Last = w.Time
	if len(w.People) < 9 || s.asset("Test") == nil {
		r.Status = "Requires test cell and crew"
		return
	}
	if w.OffShift || w.onBreak(0) {
		r.Status = "Outside staffed hours"
		return
	}
	if r.Qualified {
		if r.Requested && !r.Installed {
			w.installMethod()
		}
		return
	}
	if r.Effort%60 == 0 && (r.Spent >= r.Budget || w.Cash-s.Reserved < 100) {
		r.Status = "Budget exhausted"
		return
	}
	researcher := &w.People[8]
	if s.Bay > 0 || s.Truck > 0 && s.Arrival-w.Time < 60 {
		r.Status = "Analyst covering receiving"
		return
	}
	if r.Effort%60 == 0 {
		w.pay("Research", -100)
		r.Spent += 100
	}
	r.Effort++
	researcher.Duty = "Research"
	r.Status = "Research in progress"
	if r.Effort == 1080 {
		r.Qualified = true
		r.Status = "Qualified · $120 · 90 s installation"
		researcher.Duty = "Available"
	}
}
func (r Research) tool() string {
	if r.Focus == 0 {
		return "Grinder"
	}
	return "Test"
}
func (w *World) installMethod() {
	s := w.Site
	r := &s.Lab
	k := r.tool()
	if s.asset(k) == nil {
		r.Status = "Waiting for " + k
		return
	}
	if s.Reserved > 0 || s.Machines[1].Service != "" {
		r.Status = "Installer occupied"
		return
	}
	if r.Remaining == 0 {
		if w.Cash < 12000 {
			r.Status = "Awaiting $120"
			return
		}
		if w.Line != nil {
			i := 1
			if r.Focus == 1 {
				i = 3
			}
			c := w.Line.Cells[i]
			if c.Active != 0 || c.BlockedLot != 0 {
				r.Status = "Draining " + k
				return
			}
		}
		if w.Market != nil {
			for _, j := range w.Market.Jobs {
				for i, op := range j.Operations {
					if op.End*60 > w.Time && j.Recipe.Steps[i].Tool == k {
						r.Status = "Draining " + k
						return
					}
				}
			}
		}
		if !w.walk(&w.People[1], s.asset(k).Port) {
			return
		}
		w.pay("Upgrade "+k, -12000)
		r.Remaining = 90
	}
	r.Remaining--
	w.People[1].Duty = "Upgrade " + k
	r.Status = "Installing"
	if r.Remaining == 0 {
		r.Installed = true
		w.People[1].Duty = "Available"
		r.Status = "Revision 2 · new jobs only"
	}
}
