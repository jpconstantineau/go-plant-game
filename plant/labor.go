package plant

func (w *World) onBreak(index int) bool {
	start := 14400
	if index == 9 && w.Site != nil {
		start += 1800
	}
	t := w.Time % 86400
	if w.Factory != nil && t >= 28800 {
		t -= 28800
	}
	return t >= start && t < start+w.BreakMinutes*60
}
func (w *World) payroll() {
	var total int64
	if f := w.Factory; f != nil {
		total = f.RetiredPay
		for _, p := range f.Other {
			total += p.Wages
		}
	}
	for i := range w.People {
		p := &w.People[i]
		rate := int64(1800)
		if i == 0 {
			rate = 2400
		}
		p.Wages = (int64(p.Worked)*rate + int64(p.Overtime)*rate/2) / 3600
		total += p.Wages
	}
	if total > w.Site.Payroll {
		w.Site.Credit.protect(w.Cash, total-w.Site.Payroll, w.pay)
		w.pay("Payroll", w.Site.Payroll-total)
		w.Site.Payroll = total
	}
}
func (w *World) walk(p *Person, dest Point) bool {
	if w.Mode == "Workshop" {
		return w.workshopWalk(p, dest)
	}
	start := Point{p.X / 2, p.Z / 2}
	if start == dest {
		return true
	}
	if p.NextWalk > w.Time {
		return false
	}
	path := w.Site.path("Aisle", start, dest, true)
	if len(path) < 2 {
		p.Duty = "No aisle"
		p.NextWalk = w.Time + 10
		return false
	}
	p.X = path[1].X*2 + 1
	p.Z = path[1].Z*2 + 1
	p.Duty = "Walk to station"
	p.NextWalk = w.Time + 2 + p.Fatigue/10000
	return false
}
func (w *World) positionCrew() {
	for i, k := range []string{"Saw", "Grinder", "Assembly", "Test", "Cart", "Forklift", "Receiving", "Assembly"} {
		id := i + 2
		if len(w.People) <= id {
			break
		}
		if id >= 6 && id <= 7 && len(w.Site.Fleet) > 0 {
			continue
		}
		a := w.Site.asset(k)
		if a == nil {
			continue
		}
		p := &w.People[id]
		if w.walk(p, a.Port) && p.Duty == "Walk to station" {
			p.Duty = "Available"
		}
	}
}
func (w *World) operator(i int) int {
	a := w.Site.asset(equipment[i])
	if a == nil || w.OffShift {
		return -1
	}
	for _, id := range []int{i + 2, 9} {
		if id >= len(w.People) || w.onBreak(id) || id == 9 && i != 2 {
			continue
		}
		p := w.People[id]
		if p.Role == roles[id-1] && p.X/2 == a.Port.X && p.Z/2 == a.Port.Z && w.Time >= p.NextWalk {
			return id
		}
	}
	return -1
}

// A qualified operator already at the fixture can finish that cycle.
// Nobody comes back after clocking out. No new material is dispatched.
func (w *World) finishShift(t int) {
	for _, j := range w.Market.Jobs {
		for k, op := range j.Operations {
			if op.Operator == 0 || op.End < t || op.Output != 0 || op.Suspended || op.SetupLeft != 0 || op.End > t+30 {
				continue
			}
			a := w.Site.asset(j.station(k))
			if a == nil || a.RepairLeft > 0 {
				continue
			}
			p := &w.People[op.Operator-1]
			p.Finishing = true
			if needsTech(a.Kind) {
				w.People[2].Finishing = true
			}
		}
	}
}
func (w *World) releaseOvertime(t int) {
	for i := range w.People {
		w.People[i].Finishing = false
	}
	if t%1440 >= w.shiftEnd()+30 {
		return
	}
	for _, j := range w.Market.Jobs {
		for k, op := range j.Operations {
			if op.Operator != 0 && op.End > t && !op.Suspended && op.Output == 0 {
				w.People[op.Operator-1].Finishing = true
				if needsTech(j.Recipe.Steps[k].Tool) {
					w.People[2].Finishing = true
				}
			}
		}
	}
}
