package plant

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Portfolio struct {
	Serial                                                                                                       map[string]int `json:",omitempty"`
	Retiring                                                                                                     []string
	Vehicle, Staging, Driver, Balance, Technicians, ReworkMinutes, ExtraTrips, Retire, Retired, Attempts, Failed int
	Wait                                                                                                         string
	Estimate
	Funded, Selected []string
	Grant, Paid      int64
	NextOrder, Round int
	RepeatPolicy     int
}

func (w *World) blueprint(q Estimate) error {
	s := w.Site
	if s.Approved || s.Quote != 0 {
		return errors.New("finish or clear the existing draft")
	}
	draft := s.clone()
	start := len(draft.Layout)
	if start == 0 {
		for x := 0; x < 36; x++ {
			for _, kind := range []string{"Aisle", "Services"} {
				if err := draft.place(kind, Point{x, 4}, 0); err != nil {
					return err
				}
			}
		}
		for i, k := range []string{"Receiving", "Raw", "Cart", "WIP", "Forklift", "Hold", "Finished", "Shipping"} {
			if err := draft.place(k, Point{2 * i, 5}, 2); err != nil {
				return err
			}
		}
	}
	x := 1
	for _, a := range draft.Layout {
		if a.Z == 3 {
			x = max(x, a.X+a.Width)
		}
	}
	for _, kind := range q.Tools {
		if draft.asset(kind) != nil {
			continue
		}
		width := 1
		if slices.Contains(equipment[:], kind) {
			width = 2
		}
		if x+width > 36 {
			return errors.New("no free ports")
		}
		for _, a := range draft.Layout {
			if a.contains(Point{x, 3}) {
				return errors.New("work bay occupied")
			}
		}
		draft.Layout = append(draft.Layout, Asset{Kind: kind, State: "Draft", Point: Point{x, 3}, Port: Point{x, 4}, Width: width, Depth: 1, Cost: 50000})
		x += width
	}
	if len(draft.Layout) == start {
		return nil
	}
	// Allocate the package price to verified installation invoices.
	price := q.Build
	if start > 0 {
		price = max(0, q.Build-w.Portfolio.Build)
	}
	if price == 0 {
		price = int64(len(draft.Layout)-start) * 50000
	}
	draft.Quote = price
	for i := start; i < len(draft.Layout); i++ {
		a := &draft.Layout[i]
		a.Cost = price / int64(len(draft.Layout)-i)
		price -= a.Cost
	}
	*s = *draft
	return nil
}
func (w *World) selectProducts(text string) error {
	p := w.Portfolio
	if w.Site.Quote > 0 || w.Site.Approved || w.Site.asset("Shipping") == nil {
		return errors.New("complete installation before changing products")
	}
	lib := Library("")
	q, err := lib.Estimate(strings.Split(text, ","))
	if err != nil {
		return err
	}
	union, err := lib.Estimate(append(slices.Clone(p.Products), q.Products...))
	if err != nil {
		return err
	}
	if err = w.blueprint(union); err != nil {
		return err
	}
	for _, family := range q.Families {
		if slices.Contains(p.Funded, family) {
			continue
		}
		p.Funded = append(slices.Clone(p.Funded), family)
		p.Grant = w.Site.Quote
	}
	p.Estimate = union
	p.Selected = q.Products
	p.NextOrder = w.Time/60 + 1
	return nil
}
func (w *World) runPortfolio() {
	s := w.Site
	p := w.Portfolio
	if w.Mode == "Workshop" && len(p.Retiring) > 0 && w.Time%60 == 0 {
		w.discover()
	}
	if s.Greenfield {
		for _, name := range []string{"Truck dock", "Receiving", "Shipping", "Cart", "Forklift", "Raw", "Finished"} {
			if s.asset(name) == nil {
				s.Status = "Needs " + name
				return
			}
		}
		if s.Target == 1 {
			s.Target = 9
			s.Status = "Recruiting production crew"
		} else if s.Status == "Recruiting production crew" && len(w.People) >= 10 {
			s.Status = "Dock and stores staffed"
		}
	}
	if s.asset("Shipping") == nil || (s.Target < 8 && w.Market == nil) {
		return
	}
	if w.Market == nil {
		w.Market = &Market{Jobs: []Job{}, Orders: []Contract{}, Limit: 4, Repeat: 100, Last: map[string]string{}}
	}
	m := w.Market
	var staffed bool
	if w.Mode == "Workshop" {
		if w.Factory != nil {
			w.departments()
		}
		staffed = w.staffWorkshop(true)
	} else {
		for i, tool := range p.Tools {
			a := s.asset(tool)
			if a == nil {
				continue
			}
			id := 10 + i
			if len(w.People) < 10 {
				if s.Target == 8 && len(w.People) == 9 {
					w.People = append(w.People, Person{ID: 10, Name: "Receiving support", Role: "Standby", X: 1, Z: 9})
				}
				continue
			}
			if len(w.People) == id && w.Time%10 == 0 && s.Target >= 8 && !w.OffShift {
				if w.Cash-s.Reserved < 2500 {
					continue
				}
				w.People = append(w.People, Person{ID: id + 1, Name: fmt.Sprintf("Operator %02d", i+1), Role: tool, Duty: "Available", X: 1, Z: 9})
				w.pay("Skilled recruitment", -2500)
			}
			if len(w.People) > id {
				w.walk(&w.People[id], a.Port)
			}
		}
		staffed = len(w.People) >= 10+len(p.Tools)
	}
	w.pallets()
	if w.Mode == "Workshop" {
		w.positionTechnician()
	}
	if w.Time%60 != 0 || m.Next > w.Time/60 {
		return
	}
	t := w.Time / 60
	m.Next = t + 1
	ready := s.Reserved == 0 && s.Quote == 0
	if w.Mode == "Workshop" {
		ready = t%1440 <= 400
		if w.Factory != nil {
			// A physical card board replaces local push releases with a smaller
			// circulating pool. Existing work retains its cards until completion.
			m.Limit = 8
			if s.asset("Kanban board") != nil {
				m.Limit = 4
			}
			ready = w.office(t)
			w.inspections(t)
		}
	}
	if len(p.Selected) > 0 && t >= p.NextOrder && ready && staffed && !w.OffShift {
		w.orders(t)
		if w.Factory != nil {
			w.Factory.Office = 0
		}
		p.Round++
		p.NextOrder = t + 180
		if w.Mode == "Workshop" {
			p.NextOrder = t + 90
		}
	}
	p.Wait = ""
	w.retire(t)
	w.process(t)
	if w.Mode == "Workshop" && len(p.Retiring) > 0 && !w.OffShift {
		w.removeIdleTools()
	}
	s.Stored = 0
	s.Bay = 0
	for _, l := range m.Lots {
		if l.Place == "Store" && len(l.Sources) == 0 {
			s.Stored += l.Qty
		}
		if l.Place == "Inbound" && l.Arrive <= t {
			s.Bay++
		}
	}
	if w.Mode == "Workshop" {
		s.Bay = w.receivingOccupancy(t)
	}
	for i, n := range s.Usage {
		s.Consumed[i] += n * 59
	}
	w.meter()
}
func (w *World) orders(t int) {
	m := w.Market
	first := len(m.Orders)
	offers := w.outlook(t)
	// If the plant has no work and cannot prepay even one unit, the manager
	// secures one confirmed job on emergency terms. Never fund expansion.
	if w.Mode == "Workshop" && len(offers) > 0 &&
		!slices.ContainsFunc(offers, func(o Offer) bool { return o.Qty > 0 }) &&
		!slices.ContainsFunc(m.Jobs, func(j Job) bool { return j.Arrival == 0 || j.Arrival > t }) {
		o := &offers[0]
		o.Qty = 1
		w.Site.Credit.protect(w.Cash-w.Site.Reserved, o.product.Recipe.Cost, w.pay)
	}
	for _, offer := range offers {
		if offer.Qty == 0 {
			continue
		}
		product := offer.product
		r := product.Recipe
		m.Orders = append(m.Orders, Contract{Priority: w.Factory != nil && len(m.Orders)%3 == 1, AlternativeFor: offer.AlternativeFor, Buyer: offer.Buyer, AcceptedAt: t, Customer: r.Name, Qty: offer.Qty, Due: t + 180, Requested: t + 180, Quoted: -1, Current: -1})
		for _, i := range offer.stock {
			m.Jobs[i].Order = len(m.Orders)
			m.Jobs[i].Slots = product.Slots
		}
		if w.Site.Lab.Installed {
			for i, step := range r.Steps {
				if step.Tool == w.Site.Lab.tool() {
					r.Revision = 2
					if step.Tool == "Test" {
						r.Steps[i].Minutes = max(1, step.Minutes-1)
					}
				}
			}
		}
		for n := len(offer.stock); n < offer.Qty; n++ {
			m.addJob(r, len(m.Orders))
			j := &m.Jobs[len(m.Jobs)-1]
			j.FastSetup = r.Revision >= 2 && w.Site.Lab.Focus == 0
			j.Slots = product.Slots
			// A complete transfer batch must fit the vendor pallet, the finished
			// handling limit and staging. Leave odd remainders as separate jobs.
			if w.Factory != nil && product.Slots == 1 && n+1 < offer.Qty && 2*len(r.Parts) <= 6 && min(w.Portfolio.Vehicle, w.Portfolio.Staging) >= 2 {
				j.Batch = 2
				j.Slots *= 2
				n++
			}
			w.orderMaterials(j, product, t)
		}
	}
	if w.Mode != "Workshop" {
		for _, delay := range []int{60, 120, 170, 230, 290, 350} {
			m.Pickups = append(m.Pickups, t+delay)
		}
	}
	if w.Factory == nil && first < len(m.Orders) {
		for i, eta := range w.forecasts(t, true) {
			o := &m.Orders[i]
			o.Current = eta
			if i >= first {
				o.Quoted = eta
			}
		}
	}
}

func (p *Portfolio) policy(a Action) error {
	if a.Value < 0 || a.Value > 180 {
		return errors.New("outside policy range")
	}
	switch a.Kind {
	case "RepeatPolicy":
		if a.Value > 2 {
			return errors.New("unknown repeat order policy")
		}
		p.RepeatPolicy = a.Value
	case "Vehicle":
		p.Vehicle = a.Value
	case "Staging":
		p.Staging = a.Value
	case "Balance":
		p.Balance = a.Value
	case "Driver":
		p.Driver = a.Value
	case "Technicians":
		p.Technicians = a.Value
	case "Retire":
		p.Retire = a.Value
	}
	return nil
}

func (w *World) checkStep(st Step, station string, j *Job, t int, busy map[string]string) bool {
	p := w.Portfolio
	s := w.Site
	if s.Lab.Remaining > 0 && s.Lab.tool() == st.Tool {
		p.Wait = "Upgrade"
		return false
	}
	asset := s.asset(station)
	if asset == nil || len(s.path("Services", gate, asset.Port, true)) == 0 {
		p.Wait = "Disconnected " + st.Tool
		return false
	}
	if w.Mode != "Workshop" && st.Tool == "Coater" && s.Supply[3]-s.Usage[3] < 25 {
		p.Wait = "Waste outlet below 25"
		return false
	}
	if needsTech(st.Tool) {
		if w.Mode == "Workshop" && w.workshopHold(station) != "" {
			p.Wait = "Awaiting technician"
			return false
		}
		used := 0
		for key := range busy {
			if a := s.asset(key); a != nil && (a.Kind == "Calibration" || a.Kind == "Wiring") {
				used++
			}
		}
		if used >= p.Technicians {
			p.Wait = "Technician busy"
			return false
		}
	}
	if st.Tool == "Packer" && p.Staging < j.Slots {
		p.Wait = "Outbound staging full"
		return false
	}
	return w.toolReady(station, st, j)
}
func (w *World) chargeStep(st Step, j *Job, op *Operation, t int) {
	p := w.Portfolio
	s := w.Site
	if w.Mode != "Workshop" {
		s.Usage[0] += 30
	}
	if st.Tool == "Coater" {
		if w.Mode != "Workshop" {
			s.Usage[3] += 25
		}
		if op.Setup > 0 {
			op.End += 4
			if w.Mode == "Workshop" {
				op.Setup += 4
			}
			w.pay("Color change cleaning", -300)
		}
	}
	if st.Tool == "Balancer" && p.Balance > 0 {
		p.Balance--
		p.ReworkMinutes += st.Minutes
		op.End += st.Minutes
		w.pay("Rebalance rotor", -400)
	}
	if st.Tool == "Truing" {
		p.Attempts++
		risk := 5
		if s.Target < 9 {
			risk = 25
			op.End += 3
		}
		if s.draw(100) < risk {
			p.Failed++
			op.End += st.Minutes
			p.ReworkMinutes += st.Minutes
		}
	}
}
func (w *World) outbound(j *Job, t int) int {
	p := w.Portfolio
	s := w.Site
	if w.Factory != nil && !w.releaseCheck(j) {
		p.Wait = "Final inspection"
		return 0
	}
	carrier := 0
	if j.units() > 1 {
		carrier = 1
	}
	if len(s.Fleet) < 2 || s.Fleet[carrier].Lot != 0 || w.OffShift || w.onBreak(6+carrier) || w.Mode == "Workshop" && !w.driverReady(carrier) {
		return 0
	}
	if j.Slots > p.Vehicle {
		p.Wait = "Vehicle cannot carry " + j.Recipe.Name
		return 0
	}
	if w.Mode == "Workshop" && (s.Greenfield || s.asset(goodsRack) != nil) {
		idx := len(j.Operations) - 1
		w.routeGoods(&s.Fleet[carrier], j, j.station(idx), j.Operations[idx].Output)
		return 0
	}
	used := w.dockUsed()
	if used+j.Slots > p.Staging {
		p.Wait = "Staging full"
		return 0
	}
	last := s.asset(j.station(len(j.Operations) - 1))
	via := s.asset("Finished")
	to := s.asset("Shipping")
	if last == nil || via == nil || to == nil {
		return 0
	}
	path := s.path("Aisle", last.Port, via.Port, true)
	leg := s.path("Aisle", via.Port, to.Port, true)
	if len(path)*len(leg) == 0 {
		p.Wait = "Disconnected store"
		return 0
	}
	extra := (len(path) + len(leg) - 2) / 12
	p.ExtraTrips += extra
	id := j.Operations[len(j.Operations)-1].Output
	w.book(&s.Fleet[carrier], id, last.key(), "Shipping", "Carrier staging")
	return 0
}
func (w *World) retire(t int) {
	p := w.Portfolio
	m := w.Market
	for i := range m.Jobs {
		j := &m.Jobs[i]
		if j.Cancelled || j.Order != 0 || slices.Contains(p.Selected, j.Recipe.Code) {
			continue
		}
		safe := true
		remaining := 0
		for k, op := range j.Operations {
			if op.End > t {
				safe = false
			}
			if op.End == 0 {
				remaining += j.Recipe.Steps[k].Minutes
			}
		}
		if !safe {
			continue
		}
		if j.Released && (p.Retire == 0 || p.Retire == 1 && t-j.ReleaseAt < 5 || p.Retire == 2 && int64(remaining*100) < j.Recipe.Cost/4) {
			continue
		}
		j.Cancelled = true
		p.Retired++
		for k := range m.Lots {
			l := &m.Lots[k]
			if l.Claim == j.ID && l.Place == "Store" {
				l.Claim = 0
				if len(l.Sources) > 0 {
					l.Place = "Retirement scrap"
				}
			}
		}
	}
}

// Consolidate ready inputs per job. A delayed component needs a separate trip.
// Vehicles advance along the same aisle graph as the dedicated pump line.
func (w *World) pallets() {
	s := w.Site
	if w.Mode == "Workshop" && w.Time%60 == 0 && w.Market.NextReceiving <= w.Time/60 {
		w.Market.NextReceiving = w.Time/60 + 1
		if len(w.People) > 8 && !w.onBreak(8) && !w.OffShift {
			w.People[8].Duty = "Receiving"
		}
		w.receiving(w.Time / 60)
	}
	m := w.Market
	if len(w.People) < 9 || w.OffShift || w.onBreak(6) {
		return
	}
	if s.Greenfield {
		w.walk(&w.People[8], s.door())
	}
	if w.Mode == "Workshop" {
		w.transfer()
	}
	if len(s.Fleet) == 0 {
		cart, fork := s.asset("Cart"), s.asset("Forklift")
		if cart == nil || fork == nil {
			return
		}
		s.Fleet = []Vehicle{{Kind: "Cart", At: cart.Port, Capacity: 1}, {Kind: "Forklift", At: fork.Port, Capacity: 12}}
	}
	for i := range s.Fleet {
		v := &s.Fleet[i]
		driver := &w.People[6+i]
		if w.Mode == "Workshop" && (!w.walk(driver, v.At) || !w.driverReady(i)) {
			continue
		}
		if w.Factory != nil && v.Lot > 0 && (v.Stage == "Load" || v.Stage == "Unload") && v.Due >= w.Time {
			driver.handlingPractice()
		}
		if v.Lot > 0 && v.Due <= w.Time {
			w.drive(v)
		}
		if i == 1 && v.Lot == 0 && s.Greenfield {
			w.dockTrip(v)
		}
		if i == 1 && v.Lot == 0 && s.BayLimit > 0 {
			for k := range m.Lots {
				lot := &m.Lots[k]
				if lot.Place != "Inbound" || lot.Arrive*60 > w.Time {
					continue
				}
				bin := "Raw"
				if w.Mode == "Workshop" {
					bin = w.storage(partsRack, len(m.Jobs[lot.Claim-1].Recipe.Parts)*lot.Qty)
				}
				spill := false
				if bin == "" && s.Greenfield && w.canSpill(s.asset("Raw")) {
					bin = "Raw"
					spill = true
				}
				if bin != "" && w.book(v, lot.ID, "Receiving", bin, "Store") {
					if w.Mode == "Workshop" {
						m.Jobs[lot.Claim-1].PartsBin = bin
						if spill {
							s.asset(bin).SpillLot = lot.ID
						}
					}
					n := lot.Qty
					for j := range m.Lots {
						next := &m.Lots[j]
						if next.Place == "Inbound" && next.Claim == lot.Claim && next.Arrive*60 <= w.Time && n+next.Qty <= min(s.BayLimit, v.Capacity) {
							next.Place = "Pallet"
							n += next.Qty
						}
					}
				}
				break
			}
		}
		if w.Mode == "Workshop" && v.Lot == 0 && w.Time%5 == 0 {
			w.feed(v, w.People[6+i].ID)
		}
		driver.X = v.At.X*2 + 1
		driver.Z = v.At.Z*2 + 1
		driver.Duty = v.Kind + " · " + v.Stage
		if v.Feed.To != "" {
			driver.Duty += " · " + v.Feed.From + " → " + v.Feed.To
		}
	}
}
func (w *World) orderMaterials(j *Job, product Product, t int) {
	w.buy(j)
	eta := t + product.Lead
	if w.Mode == "Workshop" {
		eta = w.reserveKit(j, product, t)
	}
	for i := range w.Market.Lots {
		lot := &w.Market.Lots[i]
		if lot.Claim != j.ID {
			continue
		}
		lot.Place = "Inbound"
		if w.Mode == "Workshop" {
			lot.Place = "Supplier"
		}
		lot.Arrive = eta
		if strings.HasSuffix(lot.Item, " Driver") {
			lot.Arrive += w.Portfolio.Driver
		}
	}
}
