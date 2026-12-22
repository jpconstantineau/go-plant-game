package plant

import (
	"cmp"
	"slices"
)

type Need struct {
	ID, Due, Accepted, Qty, Locked, Stock, Future, Short int
}

// Supply already in transit on an internal handler or issued to work is excluded from both pools.
func Allocate(claims []Need, onHand, inbound int) []Need {
	result := slices.Clone(claims)
	index := make([]int, len(claims))
	for i := range index {
		index[i] = i
	}
	slices.SortFunc(index, func(i, j int) int {
		a, b := result[i], result[j]
		return cmp.Or(cmp.Compare(a.Due, b.Due), cmp.Compare(a.Accepted, b.Accepted), cmp.Compare(a.ID, b.ID))
	})
	for _, i := range index {
		r := &result[i]
		open := max(0, r.Qty-r.Locked)
		r.Stock = min(onHand, open)
		onHand -= r.Stock
		r.Future = min(inbound, open-r.Stock)
		inbound -= r.Future
		r.Short = open - r.Stock - r.Future
	}
	return result
}
func (m *Market) WIP() int {
	n := 0
	for _, j := range m.Jobs {
		if !j.Cancelled && j.Released && j.Ready == 0 {
			n += j.units()
		}
	}
	return n
}
func (w *World) release(t int) {
	m := w.Market
	for i := range m.Lots {
		lot := &m.Lots[i]
		if w.Portfolio == nil && lot.Place == "Inbound" && lot.Arrive <= t {
			lot.Place = "Store"
		}
	}
	count := 0
	for _, j := range m.Jobs {
		if j.Order == 0 && !j.Cancelled {
			count++
		}
	}
	r := pumps()
	var spec Product
	if w.Portfolio != nil && count < m.Stock {
		for _, p := range Library("").Catalog() {
			if p.Recipe.Code == w.Portfolio.Selected[0] {
				r = p.Recipe
				spec = p
				break
			}
		}
	}
	for count < m.Stock && w.Cash >= r.Cost {
		m.addJob(r, 0)
		j := &m.Jobs[len(m.Jobs)-1]
		if w.Portfolio != nil {
			j.Slots = spec.Slots
			w.orderMaterials(j, spec, t)
		} else {
			w.buy(j)
		}
		count++
	}
	m.Backlog = ""
	for _, i := range w.queue() {
		j := &m.Jobs[i]
		if j.Cancelled || j.Released || !j.Paid {
			continue
		}
		if m.WIP()+j.units() > m.Limit {
			m.Backlog = "WIP allowance exhausted"
			return
		}
		if m.Kit && m.materials(j.ID, j.Recipe.Parts) == nil {
			m.Backlog = "Awaiting purchased kit"
			return
		}
		j.Released = true
		j.ReleaseAt = t
	}
}

type Buyer struct {
	Delays, Slips                                                                           int
	Pack, Reserve, Received, Held, Stock, Peak, Open, ETA, Used, Shortage, Backlog, Release int
	Freight                                                                                 int64
	Delay, Express, Slipped                                                                 bool
	Orders, Consumption                                                                     []int
	Ratio                                                                                   string
}

func (w *World) replenish(t int) {
	b := &w.Market.Buyer
	if b.Delay && b.Open > 0 && (t == 4 && !b.Slipped || t == 12 && b.Delays == 2 && b.Slips == 1) {
		b.Slips++
		b.ETA += 8
		b.Slipped = true
	}
	if b.Held > 0 && t >= b.Release {
		b.Stock += b.Held
		b.Held = 0
	}
	if b.Open > 0 && t >= b.ETA {
		n := min(b.Open, 2)
		b.Received += n
		b.Held += n
		b.Open -= n
		b.Release = t + 6
		b.ETA = t + 1
	}
	b.Peak = max(b.Peak, b.Stock+b.Held)
	if t%10 == 0 {
		b.Backlog++
		b.Consumption = append(b.Consumption, 1)
	}
	if b.Backlog > 0 && b.Stock == 0 && b.Shortage == 0 {
		b.Shortage = t + 1
	}
	n := min(b.Backlog, b.Stock)
	b.Stock -= n
	b.Backlog -= n
	b.Used += n
	if t%10 != 0 {
		return
	}
	need := 2 + b.Reserve + b.Backlog - b.Stock - b.Held - b.Open
	ordered := 0
	if need > 0 && b.Open == 0 {
		ordered = max(2, (need+b.Pack-1)/b.Pack*b.Pack)
		freight := int64(200)
		lead := 10
		if b.Express {
			freight = 450
			lead = 6
		}
		debit := int64(ordered)*1000 + freight
		if debit <= w.Cash {
			w.bookCash("Seal replenishment", -debit)
			b.Freight += freight
			b.Open = ordered
			b.ETA = t + lead
		} else {
			ordered = 0
		}
	}
	b.Orders = append(b.Orders, ordered)
	// This controlled experiment draws exactly one unit per review. Demand variance is zero.
	b.Ratio = ""
}
