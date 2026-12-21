package plant

type DispatchTrial struct {
	Terms, Remaining, LaborWait, PowerWait           int
	TripPolicy                                       int
	FIFO                                             bool
	Spare, Repair, Trips, Cargo, Drop, Relief, Delay int
	Log                                              []string
}

func (w *World) priorityTrial() {
	m := w.Market
	m.Jobs = nil
	m.Pickups = []int{28, 40, 60}
	m.Orders = []Contract{{Customer: "Pump", Qty: 1, Due: 38, Quoted: 38, Current: 38, Requested: 38}, {Customer: "Drive", Qty: 1, Due: 50, Quoted: 50, Current: 50, Requested: 50}}
	m.Trial.Spare = 1
	w.Cash = 30000
	m.Ledger[0].Cents = w.Cash
	for i, r := range []Recipe{pumps(), drives()} {
		r.Parts = []string{"Blank", "Kit"}
		r.Steps = []Step{task("Saw", "Cut", 2, "Blank"), task("Grinder", "Ground", r.Steps[1].Minutes, "Cut"), task("Assembly", "Unit", 5, "Ground", "Kit"), task("Test", "Passed", 3, "Unit")}
		m.addJob(r, i+1)
	}
}
func (w *World) routeTrial(t int) {
	m := w.Market
	p := &m.Trial
	if t == 0 {
		w.bookCash("Two blanks", -2400)
		w.bookCash("Kits", -13000)
		w.bookCash("Spare", -1000)
		w.bookCash("Shift", -4000)
		m.Lots = []Lot{{ID: 1, Item: "Blank", Qty: 2, Cost: 2400, Place: "Receiving"}}
	}
	if t == 4 {
		m.Lots[0].Place = "Retired"
		for i := range m.Jobs {
			j := &m.Jobs[i]
			m.newLot(j, "Blank", 1200, []int{1})
			j.Released = true
		}
	}
	if t == 8 {
		p.Log = append(p.Log, "Pump kit delayed until 12")
	}
	if t == 12 {
		for _, i := range []int{1, 0} {
			j := &m.Jobs[i]
			id := m.newLot(j, "Kit", j.Recipe.Cost-1200, nil)
			m.Lots[id-1].Place = "Receiving"
		}
	}
	if t == 15 {
		p.Spare--
		p.Repair = 4
		p.Log = append(p.Log, "Lee issued spare · grinder stopped")
	}
	if p.Repair > 0 && t > 15 {
		m.Jobs[1].Operations[1].End++
		if t <= 17 || t > 17+p.Relief {
			p.Repair--
		}
	}
	m.complete(t)
	if p.Cargo > 0 && t == p.Drop {
		lot := &m.Lots[p.Cargo-1]
		if lot.Item == "Kit" {
			lot.Place = "Store"
		} else {
			lot.Place = "Loaded"
			m.Jobs[lot.Claim-1].Loaded = t
		}
		p.Cargo = 0
		p.Trips++
	}
	if p.Cargo == 0 {
		selected := 0
		for _, l := range m.Lots {
			if !(l.Item == "Kit" && l.Place == "Receiving" || l.Item == "Passed" && l.Place == "Store") {
				continue
			}
			if selected == 0 || !p.FIFO && m.Orders[l.Claim-1].Due < m.Orders[m.Lots[selected-1].Claim-1].Due {
				selected = l.ID
			}
		}
		if selected > 0 {
			p.Cargo = selected
			p.Drop = t + 4
			if p.Trips == 0 {
				p.Drop += p.Delay
			}
			lot := &m.Lots[selected-1]
			lot.Place = "Cart"
			p.Log = append(p.Log, "Pat · "+m.Jobs[lot.Claim-1].Recipe.Name+" "+lot.Item)
		}
	}
	w.ship(t)
	for i := range m.Orders {
		o := &m.Orders[i]
		if o.Due == t && o.Received < o.Qty {
			o.Missed = true
		}
	}
	w.work(t)
	if p.Repair > 0 {
		w.People[3].Duty = "Repair grinder"
		w.People[2].Duty = "Waiting for repair"
	}
	if p.Cargo > 0 {
		w.People[6].Duty = "Carry " + m.Lots[p.Cargo-1].Item
		w.People[6].X = 6 + max(0, 4-p.Drop+t)*3
	}
}
