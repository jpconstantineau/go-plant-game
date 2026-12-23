package plant

import (
	"encoding/json"
	"slices"
)

type Step struct {
	Tool, Output string
	Minutes      int
	Needs        []string
}
type Recipe struct {
	Code, Name, Family string
	Revision           int
	Cost, Price        int64
	Parts              []string
	Steps              []Step
}

func task(tool, out string, minutes int, needs ...string) Step {
	return Step{tool, out, minutes, needs}
}
func pumps() Recipe {
	return Recipe{"pump", "Standard pump", "Pumps", 1, 6400, 10000, []string{"Blank", "Housing", "Seal"},
		[]Step{task("Saw", "Cut", 4, "Blank"), task("Grinder", "Ground", 6, "Cut"), task("Assembly", "Pump", 5, "Ground", "Housing", "Seal"), task("Test", "Passed", 3, "Pump")}}
}
func drives() Recipe {
	return Recipe{"drive", "Compact drive", "Geared drives", 1, 9000, 18000, []string{"Blank", "Gear blank", "Bearings", "Motor"},
		[]Step{task("Saw", "Turned", 4, "Blank"), task("Grinder", "Ground", 10, "Turned"), task("Gear cutter", "Gear", 5, "Gear blank"), task("Assembly", "Drive", 5, "Ground", "Gear", "Bearings", "Motor"), task("Test", "Passed", 3, "Drive")}}
}

type Operation struct {
	Putaway                   FeedMove   `json:",omitzero"`
	Lifted                    int        `json:",omitempty"`
	Rework                    int        `json:",omitempty"`
	Hold                      string     `json:",omitempty"`
	Operator                  int        `json:",omitempty"`
	SetupLeft                 int        `json:",omitempty"`
	Moves                     []FeedMove `json:",omitempty"`
	Station                   string     `json:",omitempty"`
	Suspended                 bool
	Start, End, Output, Setup int
	Inputs                    []int
}

// Zero in older saves means a single unit.
func (j *Job) units() int { return max(1, j.Batch) }

type Job struct {
	Batch                                       int       `json:",omitempty"`
	PartsBin, GoodsBin                          string    `json:",omitempty"`
	StoredAt, RetrievedAt                       int       `json:",omitempty"`
	ReleaseCheck, Manifest, Count, Checked      int       `json:",omitempty"`
	Purchase                                    *KitOrder `json:",omitempty"`
	FastSetup                                   bool
	Slots                                       int
	Cancelled                                   bool
	Released, Paid                              bool
	ReleaseAt                                   int
	Loaded                                      int
	Recipe                                      Recipe
	Order, ID, Revision, Ready, Depart, Arrival int
	Operations                                  []Operation
}
type Contract struct {
	Priority                   bool   `json:",omitempty"`
	AlternativeFor             string `json:",omitempty"`
	Buyer                      string `json:",omitempty"`
	SetupPaid                  bool
	AcceptedAt                 int
	Whole, Missed              bool
	Fee                        int64
	Slots                      []int
	Quoted, Current, Requested int
	Refusal                    string
	Customer                   string
	Due, Qty, Received         int
}
type Market struct {
	NextReceiving int        `json:",omitempty"`
	SpareRuns     []KitOrder `json:",omitempty"`
	Trial         DispatchTrial
	Buyer         Buyer
	Finance       Credit
	Project       Project
	Missing       bool
	Repeat        int
	Limit, Stock  int
	Kit           bool
	Backlog       string
	CartFree      int
	Claims        []Need
	Jobs          []Job
	Orders        []Contract
	Lots          []Lot
	Ledger        []EntryCash
	Next, Setups  int
	Last          map[string]string
	Pickups       []int
}

func marketMode(mode string) bool {
	return mode == "Order42" || mode == "Trip" || mode == "Mixed" || mode == "Fleet" || mode == "Packs" || mode == "Rescue" || mode == "Growth" || mode == "Cover" || mode == "Priority" || mode == "Release" || mode == "Scarcity"
}
func (m *Market) clone() *Market {
	data, _ := json.Marshal(m)
	var v Market
	_ = json.Unmarshal(data, &v)
	return &v
}
func (w *World) openMarket() {
	w.Cash = 100000
	m := &Market{Repeat: 100, Limit: 4, Last: map[string]string{}, Pickups: []int{60, 90}, Orders: []Contract{{Customer: "Valley Equipment", Due: 100, Qty: 2}}}
	w.Market = m
	m.Buyer.Pack = 2
	if w.Mode == "Growth" {
		m.Orders[0].Due = 70
		m.Project = Project{Funded: true, Ready: 30, Exposure: 15400, Cap: 20000}
		m.Pickups = []int{60, 90, 120}
		w.bookCash("Fund grinder", -25000)
	}
	if w.Mode == "Scarcity" {
		m.Claims = []Need{{ID: 1, Due: 75, Qty: 2}, {ID: 2, Due: 50, Accepted: 1, Qty: 1}, {ID: 3, Due: 100, Qty: 1, Locked: 1}}
	}
	m.Ledger = []EntryCash{{0, "Opening cash", w.Cash}}
	if w.Mode == "Cover" {
		m.Project = Project{Protected: true, Suspended: true, Funded: true, Vendor: true, Reason: "Extension suspended · protect inherited demand"}
		m.Orders = []Contract{{Customer: "Union", Due: 100, Qty: 10}}
		for i := range 6 {
			r := pumps()
			r.Steps = []Step{task("Test", "Passed", 3, "Pump")}
			m.addJob(r, 1)
			j := &m.Jobs[i]
			j.Paid = true
			j.Released = true
			if i < 4 {
				j.Ready = 1
				j.Operations[0] = Operation{End: 1, Output: m.newLot(j, "Passed", 6400, nil)}
			} else {
				m.newLot(j, "Pump", 6400, nil)
			}
		}
	} else if w.Mode == "Rescue" {
		w.Cash = 70000
		m.Ledger[0].Cents = w.Cash
		m.Pickups = []int{110, 220}
		m.Orders = []Contract{{Customer: "First cycle", Qty: 12, Due: 120}, {Customer: "Second cycle", Qty: 12, Due: 230}}
		for i := range 24 {
			m.addJob(pumps(), 1+i/12)
		}
	} else if w.Mode == "Fleet" {
		m.Pickups = []int{90, 120}
		m.Limit = 8
		m.Orders = []Contract{{Customer: "North", Qty: 5, Due: 100, Whole: true, Fee: 750, Slots: []int{3, 2}}, {Customer: "East", Qty: 1, Due: 100, Slots: []int{1}}}
		for range 5 {
			m.addJob(pumps(), 1)
		}
		m.addJob(drives(), 2)
	} else {
		for _, r := range []Recipe{pumps(), drives()} {
			m.addJob(r, 1)
		}
	}

	if w.Mode == "Trip" {
		w.tripSetup()
	}
	if w.Mode == "Priority" {
		w.priorityTrial()
	}
	for i, k := range []string{"Saw", "Grinder", "Gear cutter", "Assembly", "Test", "Cart"} {
		w.People = append(w.People, Person{ID: i + 2, Role: k, Name: []string{"Sam", "Ren", "Lee", "Ali", "Kim", "Pat"}[i], X: 7 + i*4, Z: 11, Duty: "Available"})
	}
	if w.Mode == "Order42" {
		w.mixedSetup()
	}
}
func (m *Market) addJob(r Recipe, order int) {
	m.Jobs = append(m.Jobs, Job{Recipe: r, Revision: r.Revision, ID: len(m.Jobs) + 1, Order: order, Operations: make([]Operation, len(r.Steps))})
}
func (m *Market) Load(tool string) int {
	n := 0
	for _, j := range m.Jobs {
		for _, st := range j.Recipe.Steps {
			if st.Tool == tool {
				n += st.Minutes * j.units()
			}
		}
	}
	return n
}
func (w *World) bookCash(reason string, delta int64) {
	if w.Portfolio != nil {
		w.pay(reason, delta)
	} else {
		w.Cash += delta
	}
	w.Market.Ledger = append(w.Market.Ledger, EntryCash{w.Time, reason, delta})
}
func (m *Market) newLot(j *Job, item string, cost int64, parents []int) int {
	id := len(m.Lots) + 1
	m.Lots = append(m.Lots, Lot{ID: id, Item: item, Place: "Store", Qty: j.units(), Claim: j.ID, Cost: cost, Sources: parents})
	return id
}
func (w *World) buy(j *Job) {
	if j.Paid {
		return
	}
	j.Paid = true
	w.bookCash("Prepay "+j.Recipe.Name, -j.Recipe.Cost*int64(j.units()))
	remaining := j.Recipe.Cost * int64(j.units())
	for i, k := range j.Recipe.Parts {
		cost := remaining / int64(len(j.Recipe.Parts)-i)
		remaining -= cost
		id := w.Market.newLot(j, k, cost, nil)
		if w.Mode == "Release" && k == "Housing" {
			lot := &w.Market.Lots[id-1]
			lot.Place = "Inbound"
			lot.Arrive = 20
		}
	}
}
func (m *Market) complete(t int) {
	for ji := range m.Jobs {
		j := &m.Jobs[ji]
		for i, st := range j.Recipe.Steps {
			op := &j.Operations[i]
			if op.End != t || op.Output != 0 || op.End == 0 {
				continue
			}
			var cost int64
			for _, id := range op.Inputs {
				lot := &m.Lots[id-1]
				lot.Place = "Consumed"
				cost += lot.Cost
			}
			op.Output = m.newLot(j, st.Output, cost, op.Inputs)
			if op.Station != "" {
				m.Lots[op.Output-1].Place = "Output · " + op.Station
			}
			if i == len(j.Operations)-1 {
				j.Ready = t
			}
		}
	}
}
func (m *Market) materials(job int, needs []string) []int {
	ids := []int{}
	for _, item := range needs {
		found := false
		for _, lot := range m.Lots {
			if lot.Claim == job && availableLot(lot.Place) && lot.Item == item && !slices.Contains(ids, lot.ID) {
				ids = append(ids, lot.ID)
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return ids
}
func (w *World) work(t int) {
	m := w.Market
	busy := map[string]string{}
	available := map[string]bool{}
	for _, p := range w.People {
		if w.Mode == "Workshop" && w.operatorAt(p.Role) != p.ID {
			continue
		}
		if w.Portfolio != nil {
			a := w.Site.asset(p.Role)
			if a == nil || a.Port != (Point{p.X / 2, p.Z / 2}) {
				continue
			}
		}
		available[p.Role] = true
	}
	if w.Mode == "Workshop" {
		for _, key := range w.Portfolio.Tools {
			if a := w.Site.asset(key); a != nil && a.automatic() {
				available[key] = true
			}
		}
	}
	watts := 100
	var flow serviceFlow
	if w.Portfolio != nil {
		w.Site.Usage = [4]int{}
		watts = w.Site.Supply[0]
		if w.Mode == "Workshop" {
			flow = w.beginServices()
		}
	}
	for _, j := range m.Jobs {
		for i, op := range j.Operations {
			if op.End > t && !op.Suspended {
				if flow != nil {
					flow.supply(w.Site, j.station(i))
				} else if w.Portfolio != nil {
					w.Site.Usage[0] += 30
					if j.Recipe.Steps[i].Tool == "Coater" {
						w.Site.Usage[3] += 25
					}
				}
				watts -= 30
			}
		}
	}
	for _, j := range m.Jobs {
		for i, op := range j.Operations {
			if op.End > t {
				busy[j.station(i)] = j.Recipe.Name
				if op.SetupLeft > 0 {
					busy[j.station(i)] = "Setup · " + j.Recipe.Name
				}
				if op.Rework > 0 {
					busy[j.station(i)] = "Inspect and correct · " + j.Recipe.Name
				}
				if op.Suspended {
					busy[j.station(i)] = "Utility hold"
					if op.Hold != "" {
						busy[j.station(i)] = op.Hold
					}
				}
			}
		}
	}
	var staging map[string]*Operation
	if w.Mode == "Workshop" {
		staging = w.staging()
	}
	for _, ji := range w.productionQueue(t) {
		j := &m.Jobs[ji]
		if !j.Released || j.Cancelled {
			continue
		}
		for i, step := range j.Recipe.Steps {
			op := &j.Operations[i]
			if step.Tool == "Grinder" && t < m.Project.Ready {
				continue
			}
			if op.End > 0 || flow == nil && watts < 30 || t%1440 >= w.shiftEnd() || t%1440 >= 240 && t%1440 < 240+w.BreakMinutes || t%1440+step.Minutes > w.shiftEnd() {
				continue
			}
			station := step.Tool
			ids := op.Inputs
			if w.Mode == "Workshop" && op.Station != "" {
				station = op.Station
				if a := w.Site.asset(station); a == nil || a.OutputLot != 0 || staging[station] != op || !w.supplied(op) {
					continue
				}
			} else {
				ids = m.materials(j.ID, step.Needs)
				if ids == nil {
					continue
				}
				if w.Mode == "Workshop" {
					station = w.dispatchStation(step.Tool, fixture(j.Recipe, step), busy, available, staging)
					if station != "" {
						op.Station = station
						op.Inputs = ids
						staging[station] = op
					}
					continue
				}
			}
			if station == "" || busy[station] != "" || !available[station] {
				continue
			}
			if w.Portfolio != nil && !w.checkStep(step, station, j, t, busy) {
				continue
			}
			if flow != nil {
				if reason := flow.supply(w.Site, station); reason != "" {
					w.Portfolio.Wait = station + " · " + reason
					w.Site.ServiceWait++
					continue
				}
			}
			profile := j.Recipe.Code
			if w.Mode == "Workshop" {
				profile = fixture(j.Recipe, step)
				op.Operator = w.operatorAt(station)
			}
			if prev := m.Last[station]; w.Mode != "Priority" && prev != "" && prev != profile {
				op.Setup = 2
				if w.Mode == "Workshop" {
					op.Setup = changeover(step.Tool)
				}
				if step.Tool == "Grinder" && j.FastSetup {
					op.Setup = 1
				}
				m.Setups++
			}
			m.Last[station] = profile
			watts -= 30
			if w.Mode == "Workshop" {
				op.Station = station
			}
			op.Start = t
			w.consumeDie(station, j.units())
			minutes := w.cycle(op, step)
			if step.Tool == "Cure oven" {
				minutes = step.Minutes
			}
			if w.Mode == "Workshop" {
				if a := w.Site.asset(station); a.automatic() {
					minutes = (minutes + 1) / 2
				}
			}
			op.End = t + minutes*j.units() + op.Setup
			if w.Portfolio != nil {
				w.chargeStep(step, j, op, t)
				if w.Mode == "Workshop" {
					op.SetupLeft = op.Setup

				}
			}
			op.Inputs = ids
			for _, id := range ids {
				m.Lots[id-1].Place = station
			}
			busy[station] = j.Recipe.Name
			if op.SetupLeft > 0 {
				busy[station] = "Setup · " + j.Recipe.Name
			}
		}
	}
	if w.Factory == nil && w.Mode == "Workshop" && len(w.People) >= 10 && !w.OffShift {
		w.People[3].Duty = "Review material costs"
		w.People[4].Duty = "Survey demand"
		w.People[5].Duty = "Watch shipping space"
		for _, o := range m.Orders {
			if o.AcceptedAt == t {
				w.People[3].Duty = "Procure parts · " + o.Customer
				w.People[4].Duty = "Book " + o.Customer
			} else if o.Received < o.Qty {
				w.People[5].Duty = "Track " + o.Customer
			}
		}
	}
	for i := range w.People {
		p := &w.People[i]
		if p.Specialist || p.Role == "Stock auditor" || (w.Mode == "Holiday" && i == 7) || w.Portfolio != nil && i < 10 {
			continue
		}
		if w.Mode == "Workshop" && (p.Walking || p.Teaching || p.MentorID > 0) {
			continue
		}
		if w.Mode == "Workshop" && p.Role == "Workshop relief" {
			p.Duty = "Receiving support"
			continue
		}
		p.Duty = busy[p.Role]
		if w.Mode == "Workshop" {
			if a := w.Site.asset(p.Role); a != nil && a.OutputLot != 0 {
				p.Duty = "Output awaiting pickup"
			}
		}
		if p.Duty == "" && staging[p.Role] != nil {
			p.Duty = "Awaiting input delivery"
		}
		if p.Duty == "" {
			p.Duty = "Available"
		}
	}
}
func (w *World) ship(t int) {
	m := w.Market
	for i := range m.Jobs {
		j := &m.Jobs[i]
		if j.Order > 0 && j.Arrival > 0 && j.Arrival == t {
			m.Orders[j.Order-1].Received += j.units()
			m.Lots[j.Operations[len(j.Operations)-1].Output-1].Place = "Delivered"
		}
	}
	shared := w.Mode == "Workshop"
	if w.Factory != nil && hasPartLoad(m.Jobs) {
		return
	}
	if shared && (t%60 != 0 || t%1440 < 60 || t%1440 > w.shiftEnd()) || !shared && !slices.Contains(m.Pickups, t) {
		return
	}
	remaining := 4
	destination, eta := 0, 0
	for oi := range m.Orders {
		o := &m.Orders[oi]
		capacity := 12
		if len(o.Slots) > 0 {
			capacity = 0
			for i, n := range o.Slots {
				if i == 1 && m.Missing && t == m.Pickups[0] {
					continue
				}
				capacity += n
			}
		}
		var ready []int
		for i, j := range m.Jobs {
			if w.Factory != nil && (j.Manifest <= 0 || w.Factory.Trailer != oi+1) {
				continue
			}
			if j.Order == oi+1 && j.Loaded > 0 && j.Loaded <= t && j.Depart == 0 {
				ready = append(ready, i)
			}
		}
		if o.Whole && (len(ready) < o.Qty || capacity < o.Qty) {
			continue
		}
		var credit int64
		for _, i := range ready[:min(capacity, len(ready))] {
			j := &m.Jobs[i]
			if shared {
				if remaining < j.Slots {
					continue
				}
				remaining -= j.Slots
			}
			credit += j.Recipe.Price * int64(j.units())
			j.Depart = t
			j.Arrival = t + 10
			if f := w.Factory; f != nil {
				if destination == 0 {
					destination = oi + 1
					eta = w.roadTrip(t, 10+oi%4)
					f.ReturnAt = w.roadTrip(eta+2, 10+oi%4)
					f.Trailer = 0
				}
				j.Arrival = eta
			}
			if w.Mode == "Order42" && t >= 40 {
				j.Arrival += 10
			}
			m.Lots[j.Operations[len(j.Operations)-1].Output-1].Place = "Carrier"
		}
		if credit > 0 {
			w.bookCash("Dispatch "+o.Customer, credit)
			if (w.Mode == "Portfolio" || w.Mode == "Workshop") && max(eta, t+10) <= o.Due {
				w.paySetup(oi)
			}
		}
	}
}
func (w *World) trade() {
	t := w.Time / 60
	m := w.Market
	if m.Next > t {
		return
	}
	m.Next = t + 1
	if w.Mode == "Order42" {
		w.attendedTest(t)
		return
	}
	if w.Mode == "Trip" {
		w.trip(t)
		return
	}
	if w.Mode == "Priority" {
		w.routeTrial(t)
		return
	}
	if w.Mode == "Packs" {
		w.replenish(t)
	}
	if len(m.Claims) > 0 {
		stock := 0
		if t >= 30 {
			stock = 1
		}
		m.Claims = Allocate(m.Claims, stock, 2-stock)
	}
	if w.Mode == "Growth" && !w.growth(t) {
		return
	}
	if t == 0 && w.Mode != "Rescue" && w.Mode != "Cover" {
		for i := range m.Jobs {
			w.buy(&m.Jobs[i])
		}
	}
	if t == 0 {
		quoted := w.forecasts(t, true)
		current := quoted
		if m.Missing {
			current = w.forecasts(t, false)
		}
		for i := range m.Orders {
			o := &m.Orders[i]
			forecast := quoted[i]
			o.Current = current[i]
			o.Quoted = forecast
			o.Requested = o.Due
			if (forecast < 0 || forecast > o.Due) && !m.Project.Protected && w.Mode != "Rescue" {
				o.Refusal = "Capacity or pickup misses request"
			}
		}
	}
	w.process(t)
}
