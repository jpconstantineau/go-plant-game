package plant

import "slices"

type Machine struct {
	Rule, Service                    string
	Age, Limit, Faults, Down         int
	Interrupted, Issued              bool
	Remaining, Checks, Planned, Debt int
}

func siteMode(mode string) bool {
	return slices.Contains([]string{"Shell", "Defects", "Resume", "Restart", "Scrap"}, mode)
}
func (s *Site) draw(bound uint32) int {
	s.Random = 1664525*s.Random + 1013904223
	return int((uint64(s.Random) * uint64(bound)) >> 32)
}
func (s *Site) equip(mode string) {
	s.Random = 98731
	s.Spares = 1
	s.Priority = 1
	s.QualitySeed = 23457
	s.ReworkLimit = 1
	for i := range s.Machines {
		s.Machines[i] = Machine{Rule: "Resume", Limit: 7200 + s.draw(3600)}
	}
	if mode != "Shell" && mode != "Defects" {
		s.Machines[1].Limit = 240
		s.Machines[1].Rule = mode
	}
}
func (w *World) wear(i int) {
	m := &w.Site.Machines[i]
	m.Age++
	if m.Age >= m.Limit {
		m.Faults++
		m.Service = "Await technician"
		w.interrupt(i)
	}
}
func (w *World) interrupt(i int) {
	c := &w.Line.Cells[i]
	s := w.Site
	if c.Active == 0 {
		return
	}
	switch s.Machines[i].Rule {
	case "Restart":
		c.End = w.Line.Cycles[i] * 60
	case "Scrap":
		w.Line.Lots[c.Active-1].Place = "Scrapped"
		c.Active = 0
		c.End = 0
		s.Loss++
		w.Line.Released--
		w.pay("Replacement blank", -costs[0])
		w.Line.add(inputs[0], "Stores", 1, costs[0])
		s.Stored++
	}
}

// The founding installer is also qualified for service. Ongoing construction has priority.
func (w *World) service() {
	s := w.Site
	if s.SpareDue > 0 && w.Time >= s.SpareDue {
		s.Spares++
		s.SpareDue = 0
	}
	for i := range s.Machines {
		m := &s.Machines[i]
		if s.Interval > 0 && m.Age > 0 && m.Service == "" && m.Limit-m.Age <= s.Interval {
			if w.Time%86400 < s.Window*60 {
				m.Debt++
				continue
			}
			m.Service = "Preventive"
			m.Planned++
			m.Debt = 0
		}
	}
	order := []int{s.Priority}
	for i := 0; i < 4; i++ {
		if i != s.Priority {
			order = append(order, i)
		}
	}
	for _, i := range order {
		m := &s.Machines[i]
		if m.Service == "" {
			continue
		}
		if w.OffShift || w.onBreak(1) || s.Reserved > 0 {
			return
		}
		tech := &w.People[1]
		port := s.asset(equipment[i]).Port
		if !w.walk(tech, port) {
			m.Service = "Technician en route"
			return
		}
		if !m.Issued {
			if s.SpareHold || s.Spares == 0 {
				m.Service = "Await spare"
				if s.Spares == 0 && s.SpareDue == 0 && w.Cash >= 1500 {
					w.pay("Service part", -1500)
					s.SpareDue = w.Time + 120
				}
				return
			}
			s.Spares--
			m.Issued = true
			m.Remaining = 120
			if m.Faults == 0 {
				m.Remaining = 60
			}
			m.Service = "Repair"
		}
		tech.Duty = m.Service + " · " + equipment[i]
		m.Remaining--
		if m.Remaining > 0 {
			return
		}
		if m.Service == "Repair" {
			m.Service = "Verify"
			m.Remaining = 30
			return
		}
		m.Checks++
		if w.Mode == "Resume" && m.Checks == 1 && m.Faults > 0 {
			m.Remaining = 30
			return
		}
		m.Service = ""
		m.Issued = false
		m.Age = 0
		m.Limit = 7200 + s.draw(3600)
		tech.Duty = "Available"
		return
	}
}
