package plant

import (
	"fmt"
	"slices"
)

type EntryCash struct {
	At     int
	Reason string
	Cents  int64
}
type Lot struct {
	Attempt                int
	ID, Qty, Claim, Arrive int
	Item, Place            string
	Cost                   int64
	Sources                []int
}
type Cell struct {
	Name                                            string
	End, Active, BlockedLot, Busy, Starved, Blocked int
	Parts                                           [3]int
	Reason                                          string
}
type Shipment struct {
	Depart, Arrive int
	IDs            []int
	Received       bool
}
type Line struct {
	Delivered, Shortfall, Transit                          int
	Shipments                                              []Shipment
	Late, Whole                                            bool
	HoldFirst                                              bool
	Ready, Held, Storage, Shipped                          int
	ReadyTimes                                             []int
	Cells                                                  [4]Cell
	LastRelease, NextStep, Buffer, GrindingWait            int
	ETA, OnOrder, Receiving, Released                      int
	PO                                                     [3]int
	Shortage                                               string
	Lots                                                   []Lot
	Product, Customer, Supplier                            string
	Requested, Accepted, AcceptedAt, Policy, Due, Forecast int
	Declined                                               string
	Price                                                  int64
	Cycles                                                 [4]int
	Pickups                                                []int
	Ledger                                                 []EntryCash
}

func inherited(mode string) bool {
	return slices.Contains([]string{"Truck", "Paced", "FastSaw", "FastGrinder", "Whole"}, mode)
}
func lineMode(mode string) bool {
	return inherited(mode) || mode == "Quote" || mode == "Delayed" || mode == "Tight" || mode == "Grade" || mode == "Hold"
}

var equipment = [4]string{"Saw", "Grinder", "Assembly", "Test"}

func (w *World) commission() {
	w.Cash = 0
	for i, role := range []string{"Saw operator", "Grinder operator", "Assembler", "Inspector", "Buyer", "Receiver", "Sales lead"} {
		w.People = append(w.People, Person{ID: i + 2, Name: []string{"Lee Chen", "Joe Singh", "Liv Moore", "Ana Torres", "Toni Park", "Ian Brooks", "Sara Reed"}[i], Role: role})
	}
	w.Line = &Line{Storage: 12, Buffer: 12, Product: "Standard pump", Customer: "Lake Water", Supplier: "Atlas Components", Requested: 12, Policy: 1, Price: 10000, Cycles: [4]int{4, 6, 5, 3}, Pickups: []int{80, 120}}
	if w.Mode == "Hold" {
		w.Line.Storage = 1
		w.Line.HoldFirst = true
	}
	if w.Mode == "Tight" {
		w.Line.Buffer = 1
	}
	for i, name := range equipment {
		w.Line.Cells[i].Name = name
	}
	w.post("Opening grant", 1000000)
	w.post("Installed line", -620000)
	if inherited(w.Mode) {
		l := w.Line
		if w.Mode == "FastSaw" {
			l.Cycles[0] = 2
		}
		if w.Mode == "FastGrinder" {
			l.Cycles[1] = 5
		}
		l.Whole = w.Mode == "Whole"
		l.Accepted = 12
		l.Due = 80
		l.Forecast = l.forecast(0)
		l.AcceptedAt = -1
		for i, item := range inputs {
			l.add(item, "Stores", 12, 12*costs[i])
		}
		w.post("Prepaid inputs", -76800)
	}
}
func (w *World) post(reason string, cents int64) {
	w.Cash += cents
	w.Line.Ledger = append(w.Line.Ledger, EntryCash{w.Time, reason, cents})
}
func (l *Line) clone() *Line {
	copy := *l
	copy.Shipments = slices.Clone(l.Shipments)
	for i := range copy.Shipments {
		copy.Shipments[i].IDs = slices.Clone(copy.Shipments[i].IDs)
	}
	copy.ReadyTimes = slices.Clone(l.ReadyTimes)
	copy.Lots = slices.Clone(l.Lots)
	for i := range copy.Lots {
		copy.Lots[i].Sources = slices.Clone(copy.Lots[i].Sources)
	}
	copy.Pickups = slices.Clone(l.Pickups)
	copy.Ledger = slices.Clone(l.Ledger)
	return &copy
}
func (l *Line) forecast(supply int) int {
	return FirstTruck(l.Requested, l.Cycles[:], supply+5, l.Pickups, l.Transit)
}
func (l *Line) sell(now int) {
	if l.Accepted > 0 || l.Declined != "" {
		return
	}
	l.Forecast = l.forecast(10)
	for _, deadline := range []int{80, 120} {
		if l.Forecast < 0 || l.Forecast > deadline {
			l.Declined = fmt.Sprintf("Minute %d declined · earliest pickup %d", deadline, l.Forecast)
			continue
		}
		l.Due = deadline
		l.Accepted = l.Requested
		l.AcceptedAt = now
		return
	}
}

var inputs = [3]string{"Blank", "Housing", "Seal A"}
var costs = [3]int64{1200, 4200, 1000}

func (l *Line) stock(item string) int {
	qty := 0
	for _, lot := range l.Lots {
		if lot.Item == item && lot.Place == "Stores" {
			qty += lot.Qty
		}
	}
	return qty
}
func (l *Line) add(item, place string, qty int, cost int64, parents ...int) int {
	id := len(l.Lots) + 1
	l.Lots = append(l.Lots, Lot{0, id, qty, qty, 0, item, place, cost, parents})
	return id
}
func (w *World) procure() {
	l := w.Line
	if w.Time%60 != 0 || l.Accepted == 0 {
		return
	}
	minute := w.Time / 60
	if minute == 1 && l.OnOrder == 0 && !inherited(w.Mode) {
		var spend int64
		for i, item := range inputs {
			qty := max(0, l.Accepted-l.stock(item)-l.PO[i])
			l.PO[i] += qty
			l.OnOrder += qty
			spend += int64(qty) * costs[i]
		}
		if spend > 0 {
			w.post("Prepaid inputs", -spend)
			l.ETA = 8
			l.Shortage = "Awaiting supplier"
		}
	}
	if w.Mode == "Delayed" && minute == 4 {
		l.ETA = 18
		l.Shortage = "Delay · stockout until minute 20"
	}
	if l.OnOrder > 0 && minute == l.ETA {
		l.Receiving = l.OnOrder
		l.OnOrder = 0
		l.Shortage = "Unloading"
	}
	if l.Receiving > 0 && minute == l.ETA+2 {
		for i, q := range l.PO {
			if q > 0 {
				item := inputs[i]
				if i == 2 && w.Mode == "Grade" {
					item = "Seal B"
				}
				l.add(item, "Stores", q, costs[i]*int64(q))
			}
		}
		l.Receiving = 0
		l.Shortage = ""
	}
}

func (l *Line) Split(id, n int) (int, error) {
	if id < 1 || id > len(l.Lots) {
		return 0, fmt.Errorf("unknown lot")
	}
	old := l.Lots[id-1]
	if old.Place != "Stores" || n <= 0 || n >= old.Qty {
		return 0, fmt.Errorf("invalid split")
	}
	l.Lots[id-1].Place = "Retired"
	l.Lots[id-1].Claim = 0
	cost := old.Cost * int64(n) / int64(old.Qty)
	first := l.add(old.Item, old.Place, n, cost, id)
	l.add(old.Item, old.Place, old.Qty-n, old.Cost-cost, id)
	l.Lots[first-1].Claim = min(n, old.Claim)
	l.Lots[first].Claim = old.Claim - l.Lots[first-1].Claim
	return first, nil
}
func (l *Line) issue(item, place string) int {
	for _, lot := range l.Lots {
		if lot.Item != item || lot.Place != "Stores" {
			continue
		}
		id := lot.ID
		if lot.Qty > 1 {
			id, _ = l.Split(id, 1)
		}
		l.Lots[id-1].Place = place
		return id
	}
	return 0
}

var route = [5]string{"Blank", "Cut shaft", "Ground shaft", "Pump", "Tested pump"}

func (l *Line) start(i, minute int) {
	c := &l.Cells[i]
	if c.Active != 0 || c.BlockedLot != 0 || l.Cycles[i] <= 0 {
		return
	}
	for _, lot := range l.Lots {
		if lot.Place != "Queue" || lot.Item != route[i] {
			continue
		}
		if i == 2 {
			for _, item := range inputs[1:] {
				if l.stock(item) < 1 {
					c.Reason = "Missing " + item
					return
				}
			}
			c.Parts[0] = l.issue(inputs[1], c.Name)
			c.Parts[1] = l.issue(inputs[2], c.Name)
		}
		if i == 1 {
			l.GrindingWait += minute - lot.Arrive
		}
		c.Active = lot.ID
		c.End = minute + l.Cycles[i]
		c.Reason = ""
		l.Lots[lot.ID-1].Place = c.Name
		return
	}
	c.Reason = "Waiting for " + route[i]
}
func (l *Line) finish(i, minute int) {
	c := &l.Cells[i]
	if c.Active == 0 || c.End != minute {
		return
	}
	lot := &l.Lots[c.Active-1]
	lot.Place = "Used"
	sources := []int{lot.ID}
	total := lot.Cost
	for j, id := range c.Parts {
		if id != 0 {
			l.Lots[id-1].Place = "Used"
			sources = append(sources, id)
			total += l.Lots[id-1].Cost
			c.Parts[j] = 0
		}
	}
	c.BlockedLot = l.add(route[i+1], "Blocked", 1, total, sources...)
	c.Active = 0
}
func (l *Line) space(item string) bool {
	slots := 12
	if item == "Tested pump" {
		slots = l.Storage - l.Ready
	}
	if item == "Cut shaft" {
		slots = l.Buffer
	}
	for _, lot := range l.Lots {
		if lot.Item == item && (lot.Place == "Queue" || lot.Place == "Transfer") {
			slots--
		}
	}
	return slots > 0
}
func (l *Line) advance(i, minute int) {
	c := &l.Cells[i]
	if minute > 0 {
		switch {
		case c.Active != 0:
			c.Busy++
		case c.BlockedLot != 0:
			c.Blocked++
		default:
			c.Starved++
		}
	}
	l.finish(i, minute)
	if i == 3 && l.HoldFirst && c.BlockedLot > 0 && l.Held == 0 {
		l.Lots[c.BlockedLot-1].Place = "Held"
		l.Lots[c.BlockedLot-1].Claim = 0
		c.BlockedLot = 0
		l.Held++
	}
	if c.BlockedLot != 0 {
		if !l.space(route[i+1]) {
			c.Reason = "Blocked · downstream full"
			return
		}
		out := &l.Lots[c.BlockedLot-1]
		out.Place = "Transfer"
		out.Arrive = minute + 1
		c.BlockedLot = 0
	}
	l.start(i, minute)
}
func (w *World) produce() {
	l := w.Line
	if w.Time%60 != 0 || l.Accepted == 0 {
		return
	}
	minute := w.Time / 60
	if minute < l.NextStep {
		return
	}
	l.NextStep = minute + 1
	for i := range l.Lots {
		lot := &l.Lots[i]
		if lot.Place == "Transfer" && lot.Arrive == minute {
			if lot.Item == "Tested pump" {
				lot.Place = "Finished"
				l.Ready++
				l.ReadyTimes = append(l.ReadyTimes, minute)
			} else {
				lot.Place = "Queue"
			}
		}
	}
	for i := 3; i >= 0; i-- {
		l.advance(i, minute)
	}
	if minute == 60 {
		w.post("Shift costs", -18000)
	}
	w.collect(minute)
	interval := l.Cycles[0]
	if w.Mode == "Paced" {
		interval = 6
	}
	if l.space("Blank") && l.Released < l.Accepted && (l.Released == 0 || minute-l.LastRelease >= interval) {
		id := l.issue("Blank", "Transfer")
		if id != 0 {
			l.Lots[id-1].Arrive = minute + 1
			l.Released++
			l.LastRelease = minute
		}
	}
}
func (l *Line) Descends(id, source int) bool {
	if id == source {
		return true
	}
	if id <= 0 || id > len(l.Lots) || source >= id {
		return false
	}
	for _, input := range l.Lots[id-1].Sources {
		if l.Descends(input, source) {
			return true
		}
	}
	return false
}
func (l *Line) WIP() int { return l.Released - l.Ready - l.Shipped }
func (w *World) collect(minute int) {
	l := w.Line
	if slices.Contains(l.Pickups, minute) && l.Ready > 0 && (!l.Whole || l.Ready == l.Accepted-l.Shipped) {
		s := Shipment{Depart: minute, Arrive: minute + l.Transit}
		for i := range l.Lots {
			lot := &l.Lots[i]
			required := "Finished"
			if w.Site != nil {
				required = "Loaded"
			}
			if lot.Place != required || len(s.IDs) >= 12 {
				continue
			}
			s.IDs = append(s.IDs, lot.ID)
			lot.Place = "Carrier"
		}
		n := len(s.IDs)
		l.Shipments = append(l.Shipments, s)
		l.Ready -= n
		l.Shipped += n
		post := w.post
		if w.Site != nil {
			post = w.pay
		}
		post(fmt.Sprintf("Dispatch %d pumps", n), int64(n)*l.Price)
		if w.Site != nil {
			w.Site.Credit.repay(w.Cash, w.Site.Reserved+94800, w.pay)
		}
	}
	for i := range l.Shipments {
		s := &l.Shipments[i]
		if s.Received || s.Arrive != minute {
			continue
		}
		for _, id := range s.IDs {
			l.Lots[id-1].Place = "Delivered"
		}
		s.Received = true
		l.Delivered += len(s.IDs)
	}
	if minute == l.Due {
		l.Shortfall = l.Accepted - l.Delivered
		l.Late = l.Shortfall > 0
	}
}

// Validate reconciles portable checkpoints before they can replace live state.
func (w World) Validate() error {
	if w.Focus < 0 || w.Focus > len(w.Halls) || len(w.Halls) > 127 {
		return fmt.Errorf("invalid hall")
	}
	for _, h := range w.Halls {
		if h == nil || h.Time != w.Time || h.Factory == nil || len(h.Halls) > 0 {
			return fmt.Errorf("invalid campus clock")
		}
		if err := h.Validate(); err != nil {
			return err
		}
	}
	if w.Time < 0 || len(w.People) == 0 || len(w.People) > 500 {
		return fmt.Errorf("invalid plant")
	}
	l := w.Line
	if w.Market != nil && w.Site == nil {
		var balance int64
		for _, e := range w.Market.Ledger {
			balance += e.Cents
		}
		if balance != w.Cash {
			return fmt.Errorf("market cash mismatch")
		}
	}
	if w.Site != nil {
		var ledger int64
		for _, e := range w.Site.Ledger {
			ledger += e.Cents
		}
		if ledger != w.Cash {
			return fmt.Errorf("site cash mismatch")
		}
	}
	if l == nil {
		return nil
	}
	var cash int64
	for _, e := range l.Ledger {
		cash += e.Cents
	}
	if w.Site == nil && cash != w.Cash {
		return fmt.Errorf("unbalanced cash")
	}
	for i, c := range l.Cells {
		if c.Name != equipment[i] || l.Cycles[i] <= 0 {
			return fmt.Errorf("incompatible cell %d", i)
		}
		for _, id := range []int{c.Active, c.BlockedLot, c.Parts[0], c.Parts[1]} {
			if id < 0 || id > len(l.Lots) {
				return fmt.Errorf("unknown work")
			}
		}
	}
	ready, delivered, shipped := 0, 0, 0
	for i, lot := range l.Lots {
		if lot.ID != i+1 || lot.Qty <= 0 || lot.Claim < 0 || lot.Claim > lot.Qty {
			return fmt.Errorf("invalid lot")
		}
		for _, id := range lot.Sources {
			if id <= 0 || id >= lot.ID {
				return fmt.Errorf("invalid contribution")
			}
		}
		switch lot.Place {
		case "Finished":
			if w.Site == nil {
				ready += lot.Qty
			}
		case "Loaded":
			ready += lot.Qty
		case "Delivered":
			delivered += lot.Qty
			shipped += lot.Qty
		case "Carrier":
			shipped += lot.Qty
		}
	}
	if ready != l.Ready || shipped != l.Shipped || delivered != l.Delivered || l.WIP() < 0 {
		return fmt.Errorf("stock mismatch")
	}
	return nil
}
