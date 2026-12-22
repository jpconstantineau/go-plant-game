package plant

import (
	"fmt"
	"strings"
)

type ResourceTime struct{ Busy, Blocked, Idle, Unavailable int }
type Window struct {
	OrderCount, LeadMinutes, ShopCount, ShopMinutes, Inspections, FirstPass, Reworked                 int
	Start, Elapsed, WIPSeconds, Completed, Shipped, Timely, Due, Declined, Trips, Queue, Jam, LastRev int
	Sales, Variable, Expense, Utilities, CashChange                                                   int64
	Machine                                                                                           [4]ResourceTime
}
type Observation struct {
	Inspections, FirstPass, Reworked                         int
	Current, Previous                                        Window
	LastComplete, LastShip, LastTrips, LastQueue, LastLedger int
	LastUtility                                              int64
	Waits                                                    [4]int
	Reasons                                                  [4]string
}
type Diagnosis struct {
	Evidence, Advice           string
	Resource, Cause, Secondary string
	Wait, X, Z                 int
}

func (w *World) observe() {
	o := &w.Observation
	if o.Current.Elapsed == 28800 {
		o.Previous = o.Current
		o.Current = Window{Start: w.Time}
	}
	m := &o.Current
	m.Elapsed++
	m.LastRev = w.Revision
	if w.Market != nil {
		m.WIPSeconds += w.Market.WIP()
	}
	if w.Line != nil {
		m.WIPSeconds += w.Line.WIP()
	}
	if l := w.Line; l != nil {
		for i, c := range l.Cells {
			r := &m.Machine[i]
			switch {
			case c.BlockedLot != 0:
				r.Blocked++
			case c.Active > 0 && c.Reason == "":
				r.Busy++
			case c.Active != 0 || w.OffShift:
				r.Unavailable++
			default:
				r.Idle++
			}
			if c.Reason != o.Reasons[i] {
				o.Reasons[i] = c.Reason
				o.Waits[i] = 0
			}
			if c.Reason != "" {
				o.Waits[i]++
			}
		}
	}
}
func (w World) Report() Diagnosis {
	r := Diagnosis{Resource: "Entrance", X: 1, Z: 9}
	if s := w.Site; s != nil {
		r.Cause = s.Warning
		if r.Cause == "" {
			r.Cause = s.Status
		}
		if s.Jam != "" {
			r.Cause = s.Jam
			r.X = 15
			r.Z = 9
		}
		r.Secondary = s.Staffing
	}
	if p := w.Portfolio; p != nil && p.Wait != "" {
		r.Cause = p.Wait
	}
	if l := w.Line; l != nil {
		best := -1
		for i, c := range l.Cells {
			if c.Reason == "" {
				continue
			}
			rank := 0
			switch {
			case strings.HasPrefix(c.Reason, "Missing"):
				rank = 5
			case !strings.HasPrefix(c.Reason, "Waiting for "):
				rank = 4
			case strings.Contains(c.Reason, "relief"):
				rank = 3
			case c.BlockedLot > 0:
				rank = 2
			}
			wait := w.Observation.Waits[i]
			if rank < best || rank == best && wait <= r.Wait {
				if c.Reason != r.Cause {
					r.Secondary = c.Reason
				}
				continue
			}
			best = rank
			r.Wait = wait
			r.Resource = c.Name
			r.Cause = c.Reason
			r.X = 7 + 6*i
			r.Z = 9
			if w.Site != nil {
				if a := w.Site.asset(c.Name); a != nil {
					r.X = a.X*2 + 1
					r.Z = a.Z*2 + 1
				}
			}
		}
		if l.Shortage != "" {
			r.Cause = l.Shortage
			r.Resource = "Receiving"
		}
		if l.Late && w.Mode == "Truck" {
			r.Resource = "Grinder"
			r.X = 13
			r.Cause = "Pickup missed · grinder queue"
		}
	}
	switch {
	case w.Mode == "Workshop":
		s := w.Site
		down, failures := 0, 0
		for _, a := range s.Layout {
			down += a.DownMinutes
			failures += a.Failures
		}
		r.Resource = "Shipping"
		r.Cause = "Workshop activity"
		focus := s.asset("Shipping")
		if fault := w.repairTarget(); fault != nil {
			focus = fault
			r.Resource = focus.key()
			r.Cause = focus.key() + " under repair"
		}
		if focus != nil {
			r.X = focus.Port.X*2 + 1
			r.Z = focus.Port.Z*2 + 1
		}
		r.Evidence = fmt.Sprintf("%d breakdowns · %d machine-minutes interrupted · %d/%d kW", failures, down, s.Usage[0], s.Supply[0])
		r.Advice = fmt.Sprintf("%d orders · %d staging spaces · %d people", len(w.Market.Orders), w.Portfolio.Staging, len(w.People))
		r.Secondary = w.Portfolio.Wait
	case w.Line != nil:
		l := w.Line
		r.Evidence = fmt.Sprintf("Order 1 · %d/%d received · due %d min · forecast %d", l.Delivered, l.Requested, l.Due, l.Forecast)
		if l.Late {
			r.Evidence = fmt.Sprintf("Order 1 · %d/%d received by %d min", l.Accepted-l.Shortfall, l.Accepted, l.Due)
		}
		r.Advice = "Check the " + r.Resource + " timeline before changing release."
		if strings.Contains(r.Cause, "Missing") {
			r.Advice = "Review component grade in Lots before expanding capacity."
		}
		if l.Delivered == l.Requested && !l.Late {
			r.Cause = "Order delivered"
			r.Advice = "Review dispatch credits in Cash."
		}
	case w.Market != nil && len(w.Market.Orders) > 0:
		o := w.Market.Orders[0]
		for _, late := range w.Market.Orders {
			if late.Missed {
				o = late
				break
			}
		}
		r.Evidence = fmt.Sprintf("%s · due %d · forecast %d · %d/%d received", o.Customer, o.Due, o.Current, o.Received, o.Qty)
		r.Advice = "Review the contract and WIP policy."
		if o.Missed {
			r.Cause = "Missed delivery · review pickup priority"
			r.Resource = "Shipping"
		}
	case w.Site != nil:
		r.Evidence = fmt.Sprintf("Installation · $%.2f reserved", float64(w.Site.Reserved)/100)
		r.Advice = "Check access, staffing and project approvals in Build."
	default:
		r.Evidence = "Shift calendar · 08–16"
		r.Advice = "Inspect a worker to see the assigned duty."
	}
	return r
}
func (w *World) results() {
	o := &w.Observation
	m := &o.Current
	completed, shipped := 0, 0
	var ledger []EntryCash
	if l := w.Line; l != nil {
		completed = len(l.ReadyTimes)
		shipped = l.Shipped
		ledger = l.Ledger
		m.Variable += int64(shipped-o.LastShip) * 6400
		if w.Time == l.Due*60 {
			m.Due++
			if !l.Late {
				m.Timely++
			}
		}
		if w.Time == 1 && l.Declined != "" {
			m.Declined++
		}
	}
	if market := w.Market; market != nil {
		ledger = market.Ledger
		for _, j := range market.Jobs {
			if j.Ready > 0 && j.Ready*60 == w.Time {
				m.ShopCount += j.units()
				m.ShopMinutes += (j.Ready - j.ReleaseAt) * j.units()
			}
			if j.Ready > 0 {
				completed += j.units()
			}
			if j.Depart > 0 {
				shipped += j.units()
				if j.Depart*60 == w.Time {
					m.Variable += j.Recipe.Cost * int64(j.units())
				}
			}
		}
		for oi, order := range market.Orders {
			if order.Received == order.Qty && order.Qty > 0 && w.Time%60 == 0 {
				for _, j := range market.Jobs {
					if j.Order == oi+1 && j.Arrival*60 == w.Time {
						m.OrderCount++
						m.LeadMinutes += j.Arrival - order.AcceptedAt
						break
					}
				}
			}
			if order.Due*60 == w.Time && order.Refusal == "" {
				m.Due++
				if order.Received == order.Qty {
					m.Timely++
				}
			}
		}
	}
	if s := w.Site; s != nil {
		ledger = s.Ledger
		m.Inspections += s.Inspected - o.Inspections
		m.FirstPass += s.FirstPass - o.FirstPass
		m.Reworked += s.Reworked - o.Reworked
		o.Inspections = s.Inspected
		o.FirstPass = s.FirstPass
		o.Reworked = s.Reworked
		trips, queued := 0, 0
		for _, v := range s.Fleet {
			trips += v.Trips
			queued += v.Wait
		}
		m.Trips += trips - o.LastTrips
		m.Queue += queued - o.LastQueue
		o.LastQueue = queued
		o.LastTrips = trips
		if s.Belt.Blocked {
			m.Jam++
		}
		m.Utilities += s.UtilityCost - o.LastUtility
		o.LastUtility = s.UtilityCost
	}
	for o.LastLedger < len(ledger) {
		e := ledger[o.LastLedger]
		o.LastLedger++
		if e.Reason == "Opening cash" || e.Reason == "Opening grant" || e.Reason == "Founding grant" {
			continue
		}
		m.CashChange += e.Cents
		if strings.HasPrefix(e.Reason, "Dispatch") {
			m.Sales += e.Cents
		}
		switch e.Reason {
		case "Payroll", "Utilities", "Shift costs", "Service part", "Rework", "Finance charge", "Shift", "Committed payroll and overhead", "Research":
			m.Expense -= e.Cents
		}
	}
	m.Completed += completed - o.LastComplete
	m.Shipped += shipped - o.LastShip
	o.LastComplete = completed
	o.LastShip = shipped
}
