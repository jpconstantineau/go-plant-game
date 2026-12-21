package plant

type Credit struct {
	Principal, Fees, Charged int64
	Draws                    int
}

func (c *Credit) protect(cash, committed int64, post func(string, int64)) {
	amount := committed - cash
	if amount <= 0 {
		return
	}
	c.Principal += amount
	c.Draws++
	fee := (amount*5 + 99) / 100
	c.Fees += fee
	c.Charged += fee
	post("Emergency credit", amount)
}
func (c *Credit) repay(cash, reserve int64, post func(string, int64)) {
	available := max(int64(0), cash-reserve)
	fee := min(available, c.Fees)
	principal := min(available-fee, c.Principal)
	if fee > 0 {
		post("Finance charge", -fee)
		c.Fees -= fee
	}
	if principal > 0 {
		post("Principal repayment", -principal)
		c.Principal -= principal
	}
}
func (w *World) fundCycle(number int) {
	m := w.Market
	m.Finance.protect(w.Cash, 94800, w.bookCash)
	for i := range m.Jobs {
		if m.Jobs[i].Order == number {
			w.buy(&m.Jobs[i])
		}
	}
	w.bookCash("Committed payroll and overhead", -18000)
}

type Project struct {
	External                     int
	Vendor                       bool
	Funded, Protected, Suspended bool
	Allow, Ready, Revision       int
	Exposure, Cap                int64
	Reason                       string
}

func (w *World) growth(t int) bool {
	m := w.Market
	p := &m.Project
	o := &m.Orders[0]
	if t == 0 {
		p.Reason = "Ordinary policy declines · installation misses first pickup"
		if !p.Funded || p.Allow < 30 || p.Exposure > p.Cap {
			o.Refusal = p.Reason
			return false
		}
		p.Protected = true
	}
	if !p.Protected {
		return false
	}
	if t == 20 {
		p.Ready += 30
		o.Current = w.forecastOrder(t)
		p.Reason = "Commissioning slipped 30 minutes · original deadline protected"
	}
	return true
}
func (w *World) cover() {
	m := w.Market
	p := &m.Project
	if !p.Suspended || !p.Protected || !p.Vendor {
		return
	}
	shortage := m.Orders[0].Qty - len(m.Jobs)
	if shortage <= 0 {
		return
	}
	p.External = shortage
	w.bookCash("External supply · 25% premium", -5000*int64(shortage))
	for range shortage {
		r := pumps()
		r.Steps = []Step{task("Test", "Passed", 3, "Vendor lot")}
		r.Cost = 5000
		m.addJob(r, 1)
		j := &m.Jobs[len(m.Jobs)-1]
		j.Paid = true
		id := m.newLot(j, "Vendor lot", 5000, nil)
		m.Lots[id-1].Place = "Inbound"
		m.Lots[id-1].Arrive = 20
	}
}
