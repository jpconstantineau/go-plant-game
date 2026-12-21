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
	if quoted {
		sim.Market.Missing = false
	}
	sim.People = append([]Person(nil), w.People...)
	for minute := t; minute <= t+1440; minute++ {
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
	m.complete(t)
	w.release(t)
	for i := range m.Jobs {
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
