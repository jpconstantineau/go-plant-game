package plant

// One technician attends failures in installation order. The route and
// working calendar are shared by the actual and forecast plants.
func (w *World) repairTarget() *Asset {
	// Do not redirect a technician already carrying an issued part.
	for i := range w.Site.Layout {
		if w.Site.Layout[i].PartIssued {
			return &w.Site.Layout[i]
		}
	}
	for i := range w.Site.Layout {
		a := &w.Site.Layout[i]
		if a.RepairLeft > 0 {
			return a
		}
	}
	return nil
}
func (w *World) positionTechnician() {
	if len(w.People) < 3 || w.OffShift || w.onBreak(2) {
		return
	}
	person := &w.People[w.maintenanceIndex(w.technicianPost())]
	if a := w.technicianPost(); a != nil {
		if a.RepairLeft > 0 && !a.PartIssued {
			if w.walk(person, w.Site.asset("Receiving").Port) {
				person.Duty = "Collect spare · " + a.key()
				if w.Site.Spares == 0 {
					person.Duty = "Waiting for spare · " + a.key()
				}
			}
			return
		}
		if w.walk(person, a.Port) {
			person.Duty = "Supervise " + a.key()
			if a.RepairLeft > 0 {
				person.Duty = "Repair " + a.key()
			}
		}
	} else {
		person.Duty = "Inspect machinery"
	}
}
func (w *World) repairTools() {
	s := w.Site
	if len(w.Market.SpareRuns) == 0 && s.SpareDue != 0 && s.SpareDue <= w.Time {
		s.Spares++
		s.SpareDue = 0
	}
	if len(w.People) < 3 || w.OffShift || w.onBreak(2) {
		return
	}
	a := w.repairTarget()
	// Schedule one preventive visit in a quiet window, only with
	// a stocked spare. An interrupted job is never unfixtured for PM.
	if a == nil && w.Time%7200 == 0 && s.Spares > 0 {
		for i := range s.Layout {
			b := &s.Layout[i]
			if b.State == "Live" && b.ServiceAt > 0 && b.Wear*4 >= 3*b.ServiceAt && b.OutputLot == 0 && !w.occupied(b.key()) {
				b.Preventive = true
				b.RepairLeft = 5
				return
			}
		}
	}
	if a == nil {
		return
	}
	if !a.PartIssued {
		if !w.atPost(w.maintenanceIndex(a), s.asset("Receiving").Port) {
			return
		}
		if s.Spares == 0 {
			w.People[w.maintenanceIndex(a)].Duty = "Waiting for spare · " + a.key()
			s.ServiceWait++
			return
		}
		s.Spares--
		a.PartIssued = true
		const parts = 4200
		s.Credit.protect(w.Cash-s.Reserved, parts, w.pay)
		w.pay("Repair parts · "+a.key(), -parts)
		t := w.Time / 60
		s.SpareDue = (t + 20) * 60
		w.Market.SpareRuns = append(w.Market.SpareRuns, KitOrder{Supplier: "Service Parts", Stage: "Production", Parts: 1, Placed: t, Start: t, Finish: t + 2, Road: 16, ETA: t + 20, Promise: t + 20})
	}
	if !w.atPost(w.maintenanceIndex(a), a.Port) {
		return
	}
	if !w.serviceMinute(w.maintenanceIndex(a)) {
		return
	}
	a.RepairLeft--
	if a.RepairLeft == 0 {
		a.PartIssued = false
		if a.Preventive {
			a.Services++
			a.Preventive = false
		}
		a.Wear = 0
		a.ServiceAt = 0
	}
}

func (w *World) wearTool(tool string, powered bool) bool {
	s := w.Site
	a := s.asset(tool)
	if a == nil {
		return true
	}
	if a.RepairLeft > 0 {
		a.DownMinutes++
		return true
	}
	if !powered || w.onBreak(2) {
		return false
	}
	if a.ServiceAt == 0 {
		a.ServiceAt = 30 + s.draw(9) - min(a.Failures*2, 12)
	}
	a.Wear++
	if a.Wear < a.ServiceAt {
		return false
	}
	a.Failures++
	a.DownMinutes++
	a.RepairLeft = 28 + s.draw(10)
	if bay := s.asset("Maintenance bay"); bay != nil && bay.State == "Live" && s.Usage[0] >= 20 {
		a.RepairLeft /= 4
	}
	return true
}
