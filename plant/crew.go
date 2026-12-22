package plant

// Credentials persist across reassignments. The opening hand assembler is
// cross-trained on the saw. Each other post hires its own specialist.
func trade(kind string) string {
	switch kind {
	case "Assembly", "Saw":
		return "Bench and saw"
	case "Wiring", "Calibration":
		return "Electrical"
	}
	return kind
}
func (w *World) atPost(i int, port Point) bool {
	if i >= len(w.People) || w.OffShift || w.onBreak(i) {
		return false
	}
	p := w.People[i]
	return !p.Walking && p.NextWalk <= w.Time && p.X/2 == port.X && p.Z/2 == port.Z
}
func (w *World) operatorAt(key string) int {
	a := w.Site.asset(key)
	if a == nil || a.automatic() {
		return 0
	}
	for i := 10; i < len(w.People); i++ {
		p := w.People[i]
		if p.Role == key && !p.Teaching && p.qualified(trade(a.Kind)) && w.atPost(i, a.Port) {
			return p.ID
		}
	}
	return 0
}
func (w *World) driverReady(i int) bool {
	v := w.Site.Fleet[i]
	return w.atPost(6+i, v.At) && w.People[6+i].Role == v.Kind+" driver"
}
func (w *World) workshopWalk(p *Person, dest Point) bool {
	if p.NextWalk > w.Time {
		return false
	}
	if p.Walking {
		p.X, p.Z = p.WalkTo.X*2+1, p.WalkTo.Z*2+1
		p.Walking = false
	}
	start := Point{p.X / 2, p.Z / 2}
	if start == dest {
		return true
	}
	path := w.Site.path("Aisle", start, dest, true)
	if len(path) < 2 {
		p.Duty = "No aisle"
		p.NextWalk = w.Time + 10
		return false
	}
	p.Walking = true
	p.WalkTo = path[1]
	p.Duty = "Walk to station"
	p.NextWalk = w.Time + 2 + p.Fatigue/10000
	return false
}

// Existing workshop saves predate qualifications. Keep the incumbent
// credential for an occupied post. Unassigned workers cannot claim one.
func (w *World) qualifyIncumbents() {
	for i := 10; i < len(w.People); i++ {
		p := &w.People[i]
		if a := w.Site.asset(p.Role); a != nil && p.Trade == "" {
			p.Trade = trade(a.Kind)
		}
	}
}

// Product variants can share the same blank and saw fixture. Precision
// profiling and forming need longer changes than a bench fixture.
func fixture(r Recipe, step Step) string {
	if step.Tool == "Saw" && r.Family == "Pumps" {
		return "pump"
	}
	return r.Code
}
func changeover(tool string) int {
	switch tool {
	case "Grinder":
		return 3
	case "Lathe", "Mill":
		return 4
	case "Bender":
		return 5
	case "Gear cutter":
		return 6
	case "Test", "Electrical test":
		return 1
	}
	return 2
}

func needsTech(tool string) bool { return tool == "Wiring" || tool == "Calibration" }

// Repair preempts process supervision. Resume the interrupted assignment
// first, then visit a supplied electrical station in dispatch order.
func (w *World) technicianPost() *Asset {
	if a := w.repairTarget(); a != nil {
		return a
	}
	var next *Asset
	for _, j := range w.Market.Jobs {
		if j.Ready > 0 || j.Cancelled {
			continue
		}
		for i, op := range j.Operations {
			if op.Output > 0 || op.Station == "" || !needsTech(j.Recipe.Steps[i].Tool) {
				continue
			}
			if op.End > 0 {
				return w.Site.asset(op.Station)
			}
			if next == nil && w.supplied(&op) {
				next = w.Site.asset(op.Station)
			}
		}
	}
	return next
}

func (w *World) workshopHold(tool string) string {
	a := w.Site.asset(tool)
	if a == nil {
		return "Missing unit"
	}
	if a.RepairLeft > 0 {
		return "Repair"
	}
	if !a.automatic() && w.operatorAt(tool) == 0 {
		return "Awaiting operator"
	}
	if needsTech(a.Kind) && (w.technicianPost() != a || !w.atPost(2, a.Port)) {
		return "Awaiting technician"
	}
	return ""
}
