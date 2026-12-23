package plant

import "fmt"

// Two single-lane approaches connect the yard to the regional road.
// Reserve the earliest exit, including the longer bypass during roadworks.
func (w *World) roadTrip(t, distance int) int {
	f := w.Factory
	if f == nil {
		return t + distance
	}
	main := max(t, f.Road[0])
	if main%180 < 12 {
		main += 12 - main%180
	}
	bypass := max(t, f.Road[1])
	route, start, exit := 0, main, main+distance
	if bypass+distance+4 < exit {
		route, start, exit = 1, bypass, bypass+distance+4
		f.Detours++
	}
	f.GateWait += start - t
	f.Road[route] = exit
	return exit
}
func (w *World) inspections(t int) {
	f, m := w.Factory, w.Market
	if len(w.People) <= electrician {
		return
	}
	for i := inspector; i <= shipping; i++ {
		if !w.People[i].Walking {
			w.People[i].Duty = "Available"
		}
	}
	inspect := w.atPost(inspector, w.Site.asset("Receiving").Port)
	bin := w.countAt()
	count := w.atPost(inventory, w.Site.asset(bin).Port)
	load := w.atPost(shipping, w.Site.asset("Shipping").Port) && f.ReturnAt <= t
	for i := range m.Jobs {
		j := &m.Jobs[i]
		q := j.Purchase
		if q == nil {
			continue
		}
		if q.Stage == "Reject return" && q.Return <= t {
			// A supplier replaces the entire rejected kit under warranty.
			m.SpareRuns = append(m.SpareRuns, *q)
			m.SpareRuns[len(m.SpareRuns)-1].Stage = "Returned"
			eta := w.reserveKit(j, Product{Lead: q.Road + 4}, t)
			for k := range m.Lots {
				l := &m.Lots[k]
				if l.Claim != j.ID || l.Place != "Return truck" {
					continue
				}
				l.Place = "Rejected at supplier"
				id := m.newLot(j, l.Item, l.Cost, nil)
				m.Lots[id-1].Attempt = 1
				m.Lots[id-1].Place = "Supplier"
				m.Lots[id-1].Arrive = eta
			}
			continue
		}
		if q.Stage == "Inspection" && inspect {
			inspect = false
			w.People[inspector].Duty = "Inspect · " + j.Recipe.Name
			if w.serviceMinute(inspector) {
				j.Checked++
			}
			if j.Checked == 3 {
				f.Inspected++
				q.Stage = "Returning"
				if f.Inspected%9 == 0 {
					f.Rejected++
					q.Return = 0
					q.Stage = "Quarantine"
					if w.Site.Greenfield {
						q.Stage = "Rejected"
					}
					w.placeFreight(q, q.Stage)
				} else {
					q.Return = w.roadTrip(t, q.Road)
					w.placeFreight(q, "Inbound")
				}
			}
		} else if q.Stage == "Quarantine" && inspect && w.atPost(8, w.Site.door()) && w.People[8].Duty == "Receiving" {
			inspect = false
			w.People[inspector].Duty = "Return · " + j.Recipe.Name
			w.People[8].Duty = "Reload rejected kit"
			if w.serviceMinute(inspector) {
				j.Checked++
			}
			if j.Checked >= 6 {
				w.placeFreight(q, "Return truck")
				q.Stage = "Reject return"
				q.Return = w.roadTrip(t, q.Road)
				j.Checked = 0
			}
		}
		if count && j.Count < 0 && j.partsStore() == bin {
			count = false
			w.People[inventory].Duty = "Verify stock · " + j.Recipe.Name
			if w.serviceMinute(inventory) {
				j.Count++
			}
			if j.Count == 0 {
				j.Count = 1
				for k := range m.Lots {
					l := &m.Lots[k]
					if l.Claim == j.ID && l.Place == "Unverified" {
						l.Place = "Store"
					}
				}
			}
		}
	}
	if !load {
		return
	}
	remaining := 4
	for _, j := range m.Jobs {
		if j.Manifest != 0 && j.Depart == 0 {
			remaining -= j.Slots
		}
	}
	for _, index := range w.queue() {
		j := &m.Jobs[index]
		if j.Manifest == 0 && j.Slots > remaining || j.Loaded == 0 || j.Loaded >= t || j.Depart != 0 || j.Manifest > 0 {
			continue
		}
		if f.Trailer != 0 && (f.Trailer != j.Order || j.Manifest == 0 && hasPartLoad(m.Jobs)) {
			continue
		}
		f.Trailer = j.Order
		w.People[shipping].Duty = "Load · " + m.Orders[j.Order-1].Buyer
		if w.serviceMinute(shipping) {
			j.Manifest--
		}
		if j.Manifest <= -(2 + j.Slots) {
			j.Manifest = t
			f.Manifests++
			m.Lots[j.Operations[len(j.Operations)-1].Output-1].Place = fmt.Sprintf("Trailer %d", j.Order)
		}
		break
	}
}
func (w *World) verifyStore(v *Vehicle, lot *Lot) {
	if w.Factory == nil || v.Destination != "Store" {
		return
	}
	j := &w.Market.Jobs[lot.Claim-1]
	j.Count = -2
	if j.ID%7 == 0 {
		j.Count -= 8
		w.Factory.Recounts++
	}
	for k := range w.Market.Lots {
		l := &w.Market.Lots[k]
		if l.Claim == j.ID && l.Place == "Store" {
			l.Place = "Unverified"
		}
	}
}

// One mobile inspection kit per hall needs a periodic reference check.
func (w *World) releaseCheck(j *Job) bool {
	if j.ReleaseCheck > 0 {
		return true
	}
	f := w.Factory
	if f.ReleaseJob == 0 {
		f.ReleaseJob = j.ID
		return false
	}
	if f.ReleaseJob != j.ID || !w.atPost(releaseInspector, w.Site.asset(j.station(len(j.Operations)-1)).Port) {
		return false
	}
	if !w.serviceMinute(releaseInspector) {
		return false
	}
	j.ReleaseCheck--
	if f.GaugeUses == 5 {
		w.People[releaseInspector].Duty = "Calibrate gauge"
		if j.ReleaseCheck <= -4 {
			j.ReleaseCheck = 0
			f.GaugeUses = 0
			f.Calibrations++
		}
		return false
	}
	if j.ReleaseCheck > -2 {
		return false
	}
	f.GaugeUses++
	f.Releases++
	j.ReleaseCheck = w.Time / 60
	w.People[releaseInspector].Duty = "Available"
	f.ReleaseJob = 0
	return true
}
func hasPartLoad(jobs []Job) bool {
	for _, j := range jobs {
		if j.Manifest < 0 {
			return true
		}
	}
	return false
}
