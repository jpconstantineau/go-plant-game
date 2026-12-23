package plant

// FirstTruck is the dedicated-transfer capacity estimate for the reference trial.
func FirstTruck(qty int, minutes []int, moves int, pickups []int, transit int) int {
	duration, pace := moves, 0
	for _, time := range minutes {
		duration += time
		pace = max(pace, time)
	}
	duration += pace * (qty - 1)
	for _, t := range pickups {
		if t >= duration {
			return t + transit
		}
	}
	return -1
}

// Replay the actual scheduler with isolated orders, inventory, people and cash.
func (w *World) forecastOrder(t int) int { return w.forecasts(t, false)[0] }
func (w *World) forecasts(t int, quoted bool) []int {
	results := make([]int, len(w.Market.Orders))
	for i := range results {
		results[i] = -1
	}
	sim := *w
	sim.Market = w.Market.clone()
	horizon := 1440
	if w.Portfolio != nil {
		p := *w.Portfolio
		sim.Portfolio = &p
		sim.Site = w.Site.clone()
		horizon = 365

	}
	if quoted {
		sim.Market.Missing = false
	}
	sim.People = append([]Person(nil), w.People...)
	if sim.Portfolio != nil && w.Mode != "Workshop" {
		for i := 10; i < len(sim.People); i++ {
			p := &sim.People[i]
			if a := sim.Site.asset(p.Role); a != nil {
				p.X = a.Port.X*2 + 1
				p.Z = a.Port.Z*2 + 1
			}
		}
	}
	for minute := t; minute <= t+horizon; minute++ {
		if sim.Portfolio != nil {
			for sim.Time < minute*60 {
				sim.Time++
				sim.pauseTransit()
				sim.OffShift = sim.Time%86400 >= 28800
				if sim.Mode == "Workshop" {
					for i := range sim.People {
						p := &sim.People[i]
						if sim.OffShift && !p.Finishing || sim.onBreak(i) {
							p.Fatigue = max(0, p.Fatigue-10)
						} else {
							p.Fatigue = min(18000, p.Fatigue+1)
						}
					}
					sim.staffWorkshop(false)
					sim.pallets()
					sim.positionTechnician()
				} else {
					sim.pallets()
				}
			}
		}
		sim.Time = minute * 60
		sim.process(minute)
		all := true
		for i, o := range sim.Market.Orders {
			if o.Received < o.Qty {
				all = false
			} else if results[i] < 0 {
				results[i] = minute
			}
		}
		if all {
			break
		}
	}
	return results
}
func (w *World) process(t int) {
	m := w.Market
	if w.Mode == "Rescue" && (t == 0 || t == 111) {
		w.fundCycle(1 + t/111)
	}
	if w.Mode == "Cover" && t == 0 {
		w.cover()
	}
	if w.Portfolio != nil {
		power, waste := w.Site.Supply[0], w.Site.Supply[3]
		var flow serviceFlow
		if w.Mode == "Workshop" {
			if t%1440 == w.shiftEnd() {
				w.finishShift(t)
			}
			flow = w.beginServices()
			w.repairTools()
		}
		for i := range m.Jobs {
			j := &m.Jobs[i]
			for k := range j.Operations {
				op := &j.Operations[k]
				if op.End == 0 || op.Output != 0 {
					continue
				}
				drain := 0
				if j.Recipe.Steps[k].Tool == "Coater" {
					drain = 25
				}
				tool := j.station(k)
				op.Suspended = power < 30 || waste < drain
				op.Hold = ""
				if op.Suspended {
					op.Hold = "Utility hold"
				}
				if w.Mode == "Workshop" {
					op.Hold = w.workshopHold(tool)
					if w.Factory != nil && op.Hold == "" && op.Operator != 0 {
						op.Operator = w.operatorAt(tool)
					}
					if op.Hold == "" {
						op.Hold = flow.supply(w.Site, tool)
						if op.Hold != "" {
							w.Site.ServiceWait++
						}
					}
					if w.wearTool(tool, op.Hold == "") {
						op.Hold = "Repair"
					}
					op.Suspended = op.Hold != ""
				}
				if w.Mode == "Workshop" {
					if a := w.Site.asset(tool); a != nil {
						if op.Suspended {
							a.HoldMinutes++
						} else if op.SetupLeft > 0 {
							a.ChangeMinutes++
						} else {
							a.RunMinutes++
						}
					}
				}
				if op.Suspended {
					op.End++
					w.Portfolio.Wait = tool + " · " + op.Hold
				} else {
					if op.SetupLeft > 0 {
						op.SetupLeft--
					} else if w.Factory != nil && op.Operator > 0 {
						if skill := w.People[op.Operator-1].experience(j.Recipe.Steps[k].Tool); skill != nil {
							skill.Minutes++
						}
					}
					if w.Mode == "Workshop" && op.End == t && op.Operator > 0 && op.Rework == 0 {
						w.inspectWork(op)
					}
					power -= 30
					waste -= drain
				}
			}
		}
	}
	// A later fault in this pass can call the supervisor away from a
	// different unit. Finish the elapsed minute, then release the technician.
	if w.Mode == "Workshop" && w.repairTarget() != nil {
		for i := range m.Jobs {
			j := &m.Jobs[i]
			for k := range j.Operations {
				op := &j.Operations[k]
				if op.End > t && !op.Suspended && needsTech(j.Recipe.Steps[k].Tool) {
					op.Suspended = true
					op.Hold = "Awaiting technician"
				}
			}
		}
	}
	if w.Mode == "Workshop" && w.OffShift {
		w.releaseOvertime(t)
	}
	m.complete(t)
	if w.Mode == "Workshop" {
		if !w.OffShift && !w.onBreak(0) {
			for i := range w.Site.Layout {
				a := &w.Site.Layout[i]
				if a.State == "Live" && a.zone() {
					a.Monitored++
				}
			}
		}
		for _, j := range m.Jobs {
			for _, op := range j.Operations {
				if op.Output > 0 && op.End == t {
					if a := w.Site.asset(op.Station); a != nil {
						a.Completed += j.units()
					}
				}
			}
		}

		w.syncOutputs()
		w.carryingCost(t)
	}
	w.release(t)
	for _, i := range w.queue() {
		j := &m.Jobs[i]
		if j.Order > 0 && j.Ready > 0 && j.Loaded == 0 && m.CartFree <= t {
			travel := 4
			if w.Portfolio != nil {
				travel = w.outbound(j, t)
				if travel == 0 {
					continue
				}
			}
			j.Loaded = t + travel
			m.CartFree = j.Loaded
		}
	}
	w.ship(t)
	if w.Mode == "Rescue" {
		m.Finance.repay(w.Cash, 94800, w.bookCash)
	}
	for i := range m.Orders {
		o := &m.Orders[i]
		if o.Due == t && !o.Missed && o.Received < o.Qty {
			o.Missed = true
			m.Repeat = max(0, m.Repeat-10)
			if o.Fee > 0 {
				w.bookCash("Late fee "+o.Customer, -o.Fee)
			}
		}
	}
	w.work(t)
}
