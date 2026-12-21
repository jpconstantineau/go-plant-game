package plant

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strings"
)

type ShiftDraw struct{ Mix, Delay, Pack, Repair int }
type Score struct {
	Due, Timely, Shipped, Overdue, Queue, Offered, Accepted int
	Profit, Low                                             int64
}
type Attempt struct {
	Built, Connected                           bool
	Commissioned                               int
	Debt, Verify, Spares, Repair, Wear, Unpaid int
	Seed, Goal, Result, Status                 string
	Draw                                       [5]ShiftDraw
	History, BaseHistory                       [5]Score
	ClosingPolicy                              [5]int
	Strategy, Length, Finished                 int
	Scored, Free                               bool
	Base                                       Score
	Score
}

func isRescue(k string) bool {
	return slices.Contains([]string{"Busy", "Kits", "Cheap", "Holiday", "Second"}, k)
}

func (w *World) startRescue() {
	w.openMarket()
	h := fnv.New64a()
	h.Write([]byte(w.ID))
	seed := h.Sum64()
	r := rand.New(rand.NewPCG(seed, 731))
	a := Attempt{Seed: fmt.Sprintf("%016x", seed), Length: 5, Goal: "Meet all inherited promises"}
	for i := range a.Draw {
		a.Draw[i] = ShiftDraw{1 + r.IntN(3), 12 + r.IntN(9), 10 + r.IntN(3), 7 + r.IntN(6)}
	}
	w.Cash = 240000
	if w.Mode == "Busy" {
		a.Goal = "Ship at least baseline units in five shifts, halve grinder queue minutes and keep overdue units at baseline or below."
	}
	if w.Mode == "Kits" {
		a.Length = 3
		a.Goal = "Deliver all three cohorts by minute 85 of their shift. One cart, one crossing. Each first housing is at receiving."
	}
	if w.Mode == "Cheap" {
		w.Cash = 73000
		a.Length = 2
		a.Goal = "Two replenishments · positive available cash, 90% on-time orders and accept 80% of offered units. $100 committed per cycle."
	}
	if w.Mode == "Holiday" {
		a.Goal = "Five shifts · clear grinder service debt, pay all bills, deliver 90% of orders on time. One outstanding service and one spare."
		a.Debt = 1
		a.Spares = 1
		w.People = append(w.People, Person{ID: 8, Name: "Rosa", Role: "Technician", Duty: "Await service", X: 12, Z: 12})
	}
	if w.Mode == "Second" {
		a.Goal = "Five shifts · commission a second grinder hall, deliver all inherited promises and grow operating profit 10%. No grants."
		w.People = append(w.People, Person{ID: 8, Name: "Patricia", Role: "Annex grinder", Duty: "Await project", X: 25, Z: 11})
	}
	a.Low = w.Cash
	w.Market = &Market{Jobs: []Job{}, Orders: []Contract{}, Limit: 12, Repeat: 100, Last: map[string]string{}, Ledger: []EntryCash{{0, "Opening cash", w.Cash}}}
	w.Attempt = &a
	sim := *w
	sim.Market = w.Market.clone()
	sim.People = slices.Clone(w.People)
	base := a
	sim.Attempt = &base
	for d := range a.Length {
		for i := 0; i <= 480; i++ {
			minute := d*1440 + i
			sim.Time = minute * 60
			sim.rescueMinute(minute)
		}
	}
	a.Base = base.Score
	a.BaseHistory = base.History
	a.Status = fmt.Sprintf("Opening obligations · %d units over %d shifts", a.Base.Offered, a.Length)
}
func (w *World) batch(t, n int, d ShiftDraw) {
	m := w.Market
	a := w.Attempt
	if w.Mode == "Busy" {
		m.Project.Ready = t + d.Delay
		a.Status = fmt.Sprintf("Grinder service window · minutes %d–%d", t, m.Project.Ready)
		if a.Strategy == 2 && t == 0 {
			w.bookCash("Capital", -24000)
		}
	}
	a.Offered += n
	if w.Mode == "Cheap" {
		d.Mix = 0
		if a.Strategy == 2 {
			n = 6
		}
		pack := n
		freight := int64(3200)
		if a.Strategy == 0 {
			pack = d.Pack
			freight = 0
		}
		debit := int64(pack)*6400 + freight
		if !a.Scored {
			a.Low = min(a.Low, w.Cash-10000-debit)
		}
		m.Finance.protect(w.Cash, 10000+debit, w.bookCash)
		if extra := pack - n; extra > 0 {
			w.bookCash("Pack surplus", -int64(extra)*6400)
			m.Buyer.Stock += extra
		}
		if freight > 0 {
			w.bookCash("Small-lot freight", -freight)
		}
		a.Status = fmt.Sprintf("Prepaid %d kits · %d surplus · lead %d min · %d credit draws", pack, m.Buyer.Stock, d.Delay, m.Finance.Draws)
	}
	a.Accepted += n
	due := t + 180
	if w.Mode == "Kits" {
		due = t + 85
		d.Mix = 0
	}
	m.Orders = append(m.Orders, Contract{Customer: fmt.Sprintf("Cohort %d", len(m.Orders)+1), Qty: n, Due: due, Requested: due, AcceptedAt: t, Quoted: due, Current: due})
	for i := range n {
		r := pumps()
		if i < d.Mix {
			r = drives()
		}
		if w.Mode == "Busy" && a.Strategy == 2 {
			r.Steps[0].Minutes = 2
		}
		m.addJob(r, len(m.Orders))
		j := &m.Jobs[len(m.Jobs)-1]
		w.buy(j)
		if w.Mode == "Cheap" {
			for i := range m.Lots {
				l := &m.Lots[i]
				if l.Claim == j.ID {
					l.Place = "Inbound"
					l.Arrive = t + d.Delay
				}
			}
		}
		if w.Mode == "Kits" && i == 0 {
			for k := range m.Lots {
				lot := &m.Lots[k]
				if lot.Claim == j.ID && lot.Item == "Housing" {
					lot.Place = "Receiving"
					lot.Arrive = t + d.Delay
				}
			}
		}
	}
	m.Pickups = append(m.Pickups, due-10, t+350)
	w.bookCash("Shift costs", -10000)
}
func (w *World) rescueMinute(t int) {
	a := w.Attempt
	m := w.Market
	if a.Scored {
		saved := a.Score
		defer func() { a.Score = saved }()
	}
	if m.Next > t {
		return
	}
	m.Next = t + 1
	day, minute := t/1440, t%1440
	if minute > 480 {
		return
	}
	d := a.Draw[day%a.Length]
	if minute == 0 {
		n := 8
		if w.Mode == "Kits" {
			n = 3
		}
		w.batch(t, n, d)
	}
	if w.Mode == "Busy" {
		m.Limit = 12
		if a.Strategy == 1 {
			m.Limit = 2
		}
	}
	if w.Mode == "Kits" {
		a.Status = "Kits at assembly · crossing clear"
		for i := range m.Lots {
			lot := &m.Lots[i]
			if lot.Place == "Receiving" || lot.Place == "Cart" {
				if lot.Place == "Receiving" && t >= lot.Arrive {
					if a.Strategy != 1 {
						m.CartFree = max(m.CartFree, day*1440+80)
					}
					if m.CartFree <= t {
						lot.Place = "Cart"
						lot.Arrive = t + 4
						m.CartFree = t + 4
					}
				} else if lot.Place == "Cart" && t >= lot.Arrive {
					lot.Place = "Store"
				}
				a.Status = fmt.Sprintf("Housing #%d · %s · crossing occupied until %d", lot.ID, lot.Place, max(lot.Arrive, m.CartFree))
				if a.Strategy == 2 {
					a.Status += " · extra fleet denied"
				}
			}
		}
	}
	if w.Mode == "Second" {
		if a.Strategy > 0 && !a.Built && w.Cash >= 40000 {
			w.bookCash("Capital", -40000)
			a.Built = true
		}
		if a.Built && !a.Connected && a.Strategy == 1 && w.Cash >= 5000 {
			w.bookCash("Capital", -5000)
			a.Connected = true
		}
		if minute == 0 {
			m.Project.Ready = t + d.Delay
		}
		if minute == 25 && a.Connected {
			if a.Commissioned == 0 {
				a.Commissioned = day + 1
			}
			m.Orders = append(m.Orders, Contract{Customer: fmt.Sprintf("Annex %d", day+1), Due: t + 155, Requested: t + 155, AcceptedAt: t, Qty: 2, Quoted: t + 155, Current: t + 155})
			for range 2 {
				r := pumps()
				r.Steps[1].Tool = "Annex grinder"
				m.addJob(r, len(m.Orders))
				w.buy(&m.Jobs[len(m.Jobs)-1])
			}
			w.bookCash("Shift costs", -1200)
		}
		a.Status = fmt.Sprintf("Service outage to minute %d · built %t · connected %t · commissioned shift %d", m.Project.Ready, a.Built, a.Connected, a.Commissioned)
	}
	if w.Mode == "Holiday" {
		tech := &w.People[7]
		if minute == 0 {
			if day > 0 {
				a.Debt++
				a.Spares++
				w.bookCash("Service part", -1500)
			}
			a.Wear = d.Delay
			if a.Strategy != 0 && a.Spares > 0 {
				a.Spares--
				a.Repair = d.Repair
				if a.Strategy == 2 {
					a.Unpaid += 2500
				} else {
					w.bookCash("Maintenance", -2500-int64(a.Unpaid))
					a.Unpaid = 0
				}
			}
		}
		switch {
		case a.Repair > 0:
			tech.Duty = "Repair grinder"
			if minute > 0 {
				a.Repair--
				if a.Repair == 0 {
					a.Verify = 3
				}
			}
		case a.Verify > 0:
			tech.Duty = "Verify grinder"
			a.Verify--
			if a.Verify == 0 {
				a.Debt = 0
			}
		default:
			tech.Duty = "Available"
		}
		if a.Debt > 0 {
			m.Project.Ready = t + 1
			if minute >= a.Wear {
				tech.Duty = "Stopped · unsafe wear"
			}
		}
		a.Status = fmt.Sprintf("%s · %d overdue · %d min repair · %d min verify · %d spares · unpaid $%.2f", tech.Duty, a.Debt, a.Repair, a.Verify, a.Spares, float64(a.Unpaid)/100)
	}
	w.process(t)
	if w.Mode == "Cheap" {
		m.Finance.repay(w.Cash, 10000, w.bookCash)
	}
	if w.Mode == "Busy" && minute < 480 && !a.Scored {
		for _, j := range m.Jobs {
			if j.Operations[0].Output != 0 && j.Operations[1].End == 0 {
				a.Queue++
			}
		}
	}
	if a.Scored {
		return
	}
	a.Low = min(a.Low, w.Cash)
	if minute == 480 {
		a.Finished++
		a.Due = len(m.Orders)
		a.Timely = 0
		a.Shipped = 0
		a.Overdue = 0
		for _, o := range m.Orders {
			if !o.Missed && o.Received == o.Qty {
				a.Timely++
			}
			a.Overdue += o.Qty - o.Received
		}
		for _, j := range m.Jobs {
			if j.Depart > 0 {
				a.Shipped++
			}
		}
		a.Profit = 0
		for _, e := range m.Ledger {
			if e.Reason == "Opening cash" || e.Reason == "Grant" || e.Reason == "Emergency credit" || e.Reason == "Principal repayment" || e.Reason == "Capital" {
				continue
			}
			a.Profit += e.Cents
		}
		a.History[day] = a.Score
		a.ClosingPolicy[day] = a.Strategy
		if a.Finished == a.Length {
			a.evaluate(w.Mode)
		}
	}
}
func (a *Attempt) evaluate(k string) {
	a.Scored = true
	var checks []string
	pass := a.Due > 0
	check := func(ok bool, label string) {
		icon := "OK"
		if !ok {
			icon = "FAIL"
			pass = false
		}
		checks = append(checks, icon+" · "+label)
	}
	switch k {
	case "Second":
		check(a.Commissioned > 0 && a.Commissioned <= 5, fmt.Sprintf("Commissioned shift %d", a.Commissioned))
		check(a.Timely == a.Due, fmt.Sprintf("On time %d/%d", a.Timely, a.Due))
		check(a.Base.Profit > 0 && a.Profit*10 >= a.Base.Profit*11, fmt.Sprintf("Operating $%.2f vs baseline $%.2f (+10%% required)", float64(a.Profit)/100, float64(a.Base.Profit)/100))
	case "Holiday":
		check(a.Debt == 0, fmt.Sprintf("Overdue %d", a.Debt))
		check(a.Unpaid == 0, fmt.Sprintf("Unpaid $%.2f", float64(a.Unpaid)/100))
		check(a.Timely*10 >= a.Due*9, fmt.Sprintf("On time %d/%d ≥ 90%%", a.Timely, a.Due))
	case "Cheap":
		check(a.Low > 0, fmt.Sprintf("Lowest available $%.2f > $0", float64(a.Low)/100))
		check(a.Timely*10 >= 9*a.Due, fmt.Sprintf("On time %d/%d ≥ 90%%", a.Timely, a.Due))
		check(a.Offered > 0 && a.Accepted*5 >= 4*a.Offered, fmt.Sprintf("Accepted %d/%d ≥ 80%%", a.Accepted, a.Offered))
	case "Busy":
		check(a.Shipped >= a.Base.Shipped, fmt.Sprintf("Shipped %d ≥ %d", a.Shipped, a.Base.Shipped))
		check(a.Queue*2 <= a.Base.Queue, fmt.Sprintf("Queue %d ≤ %d piece-min", a.Queue, a.Base.Queue/2))
		check(a.Overdue <= a.Base.Overdue, fmt.Sprintf("Overdue %d ≤ %d", a.Overdue, a.Base.Overdue))
	default:
		check(a.Timely == a.Due, fmt.Sprintf("On time %d/%d", a.Timely, a.Due))
	}
	a.Result = "Failed"
	if pass {
		a.Result = "Passed"
	}
	a.Result += "\n" + strings.Join(checks, "\n")
}
