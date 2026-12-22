package plant

// One technician attends failures in installation order. The route and
// working calendar are shared by the actual and forecast plants.
func (w *World) repairTarget() *Asset {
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
	person := &w.People[2]
	if a := w.technicianPost(); a != nil {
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
	if len(w.People) < 3 || w.OffShift || w.onBreak(2) {
		return
	}
	a := w.repairTarget()
	if a == nil || !w.atPost(2, a.Port) {
		return
	}
	a.RepairLeft--
	if a.RepairLeft == 0 {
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
	if !powered || w.OffShift || w.onBreak(2) {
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
	if s.asset("Maintenance bay") != nil {
		a.RepairLeft /= 4
	}
	const parts = 4200
	s.Credit.protect(w.Cash-s.Reserved, parts, w.pay)
	w.pay("Repair parts · "+tool, -parts)
	return true
}

func (w *World) serviceLoad() int {
	if w.Mode == "Workshop" && w.Site.asset("Maintenance bay") != nil {
		return 20
	}
	return 0
}
