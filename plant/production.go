package plant

var requirements = [4][4]int{{20, 0, 5, 0}, {60, 20, 10, 12}, {12, 0, 10, 0}, {30, 5, 0, 5}}

type job struct{ cell, worker, lot, housing, seal int }

func (l *Line) find(item, place string) int {
	for _, lot := range l.Lots {
		if lot.Item == item && lot.Place == place {
			return lot.ID
		}
	}
	return 0
}

// Select eligible work first. Request all services together before issuing any material.
func (w *World) runCells() {
	l := w.Line
	s := w.Site
	var candidates []job
	var loads []Load
	for _, i := range []int{1, 3, 0, 2} {
		c := &l.Cells[i]
		if s.Lab.Remaining > 0 && s.Lab.tool() == c.Name {
			c.Reason = "Upgrade"
			continue
		}
		c.Reason = ""
		m := &s.Machines[i]
		if m.Service != "" {
			m.Down++
			c.Reason = m.Service
			continue
		}
		if c.BlockedLot != 0 {
			c.Blocked++
			c.Reason = "Awaiting handler"
			continue
		}
		j := job{cell: i, worker: w.operator(i), lot: c.Active}
		if s.draining(i) && c.Active == 0 && l.find(route[i], "Queue") == 0 {
			c.Reason = "Relocation"
			continue
		}
		if j.lot == 0 {
			j.lot = l.find(route[i], "Queue")
			if j.lot == 0 {
				c.Reason = "Waiting for " + route[i]
				c.Starved++
				continue
			}
			if i == 2 {
				j.housing = l.find(inputs[1], "Kit")
				j.seal = l.find(inputs[2], "Kit")
				if j.housing == 0 || j.seal == 0 {
					c.Reason = "Awaiting assembly kit"
					c.Starved++
					continue
				}
			}
		}
		// Grinding and bench tests need attendance for setup only.
		if j.worker < 0 && (c.Active == 0 || i == 0 || i == 2) {
			c.Reason = "Waiting for qualified relief"
			continue
		}
		candidates = append(candidates, j)
		loads = append(loads, Load{equipment[i], requirements[i]})
	}
	if s.Belt.Live && s.Belt.Drain {
		w.drainBelt()
	}
	if s.Belt.Live {
		loads = append(loads, Load{"Grinder", [4]int{5}})
	}
	reasons := s.Allocate(loads)
	if s.Belt.Live {
		b := &s.Belt
		b.Powered = reasons[len(reasons)-1] == ""
		if id := b.Tick(b.Powered, w.queued("Cut shaft") < 1); id != 0 {
			l.Lots[id-1].Place = "Queue"
			l.Lots[id-1].Arrive = w.Time
		}
	}
	for idx, j := range candidates {
		i := j.cell
		c := &l.Cells[i]
		if reasons[idx] != "" {
			c.Reason = reasons[idx]
			if !s.Machines[i].Interrupted {
				w.interrupt(i)
				s.Machines[i].Interrupted = true
			}
			continue
		}
		if c.Active == 0 {
			c.Active = j.lot
			c.End = l.Cycles[i] * 60
			c.Parts = [3]int{j.housing, j.seal}
			if i == 1 {
				l.GrindingWait += w.Time - l.Lots[j.lot-1].Arrive
			}
			for _, id := range []int{j.lot, j.housing, j.seal} {
				if id != 0 {
					l.Lots[id-1].Place = c.Name
				}
			}
		}
		if j.worker >= 0 {
			p := &w.People[j.worker]
			p.Duty = "Run " + c.Name
			if (i == 0 || i == 2) && p.Fatigue > 10000 && w.Time%10 == 0 {
				continue
			}
		}
		s.Machines[i].Interrupted = false
		c.Busy++
		c.End--
		if c.End == 0 {
			input := c.Active
			l.finish(i, 0)
			if i == 3 {
				w.inspect(input)
			}
		}
		w.wear(i)
	}
	w.meter()
}
