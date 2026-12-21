package plant

func (w *World) tripSetup() {
	m := w.Market
	m.Jobs = nil
	m.Orders[0].Qty = 3
	r := pumps()
	r.Steps = []Step{task("Assembly", "Pump", 5, "Ground", "Housing", "Seal")}
	for range 3 {
		m.addJob(r, 1)
		j := &m.Jobs[len(m.Jobs)-1]
		j.Released = true
		j.Paid = true
		m.newLot(j, "Housing", 2000, nil)
		m.newLot(j, "Seal", 400, nil)
		id := m.newLot(j, "Ground", 4000, nil)
		m.Lots[id-1].Place = "Receiving"
	}
}
func (w *World) trip(t int) {
	m := w.Market
	p := &m.Trial
	if t == 0 && p.TripPolicy == 2 {
		p.Log = append(p.Log, "No destination space · choose shafts")
	}
	if t == 10 || t == 20 {
		p.Trips++
		if (t == 10) == (p.TripPolicy != 1 && p.TripPolicy != 4) {
			for i := range m.Lots {
				l := &m.Lots[i]
				if l.Item == "Ground" {
					if p.TripPolicy >= 3 {
						l.Item = "Wrong grade"
						p.Log = append(p.Log, "Shaft grade mismatch")
					}
					l.Place = "Store"
				}
			}
			p.Log = append(p.Log, "Three shafts unloaded")
		} else {
			for range 3 {
				m.Lots = append(m.Lots, Lot{ID: len(m.Lots) + 1, Item: "Housing", Qty: 1, Place: "Store"})
			}
			p.Log = append(p.Log, "Three extra housings unloaded")
		}
	}
	w.process(t)
	if t < 20 {
		w.People[6].Duty = "Transfer kits"
		w.People[6].X = 4 + t%10
	}
}

// One mixed order with a fixed opening balance after procurement and payroll.
// The two pump packs split into individual job units for the common dispatcher.
func (w *World) mixedSetup() {
	m := w.Market
	m.Jobs = nil
	w.Cash = 50000
	m.Ledger[0].Cents = w.Cash
	m.Orders = []Contract{{Customer: "Order 42", Qty: 5, Due: 60, Quoted: 60, Current: 60, Requested: 60}}
	m.Pickups = []int{10, 40, 80}
	m.Trial.Remaining = 10
	w.People[5].Name = "Mira"
	w.People[2].Name = "Leon"
	m.Lots = []Lot{{ID: 1, Item: "Pumps P", Place: "Retired", Qty: 4, Cost: 25600},
		{ID: 2, Item: "P1", Place: "Retired", Qty: 2, Cost: 12800, Sources: []int{1}},
		{ID: 3, Item: "P2", Place: "Retired", Qty: 2, Cost: 12800, Sources: []int{1}}}
	for i := range 4 {
		r := pumps()
		r.Steps = []Step{task("Test", "Passed", 3, "Pump")}
		m.addJob(r, 1)
		j := &m.Jobs[i]
		j.Paid = true
		j.Released = true
		j.Ready = 1
		j.Loaded = 10 + 30*(i/2)
		id := m.newLot(j, "Passed", 6400, []int{2 + i/2})
		m.Lots[id-1].Place = "Staged"
		j.Operations[0] = Operation{Output: id, Inputs: []int{2 + i/2}}
	}
	r := drives()
	r.Steps = []Step{task("Test", "Passed", 10, "Drive")}
	m.addJob(r, 1)
	j := &m.Jobs[4]
	j.Paid = true
	j.Released = true
	m.newLot(j, "Drive", 9000, nil)
}
func (w *World) attendedTest(t int) {
	m := w.Market
	p := &m.Trial
	j := &m.Jobs[4]
	op := &j.Operations[0]
	mira, leon := &w.People[5], &w.People[2]
	if t == 20 {
		op.Start = t
		op.Inputs = m.materials(j.ID, []string{"Drive"})
		m.Lots[op.Inputs[0]-1].Place = "Test"
		mira.Duty = "Test drive"
	}
	// At t settle the preceding minute first, then apply attendance changes.
	if t > 20 && p.Remaining > 0 {
		start := t - 1
		restore := 30
		if p.Terms == 1 {
			restore++
		}
		switch {
		case start >= 24 && start < 27:
			p.LaborWait++
		case start >= 25 && start < restore:
			p.PowerWait++
		default:
			p.Remaining--
		}
		if p.Remaining == 0 {
			op.End = t
			m.complete(t)
			j.Loaded = t + 4
			leon.Duty = "Available"
			w.People[6].Duty = "Load drive"
		}
	}
	if t == 24 {
		mira.Duty = "Break"
		leon.Duty = "Walk to test"
	}
	if t >= 24 && t < 27 {
		leon.X = 12 + (t-24)*4
	}
	if t == 27 {
		leon.X = 23
		leon.Duty = "Wait for power"
	}
	if t >= 30 && p.Remaining > 0 && (p.Terms != 1 || t > 30) {
		leon.Duty = "Test drive"
	}
	if t == j.Loaded && t > 0 {
		w.People[6].Duty = "Available"
	}
	w.ship(t)
	if t == 60 && m.Orders[0].Received < 5 {
		m.Orders[0].Missed = true
	}
}
