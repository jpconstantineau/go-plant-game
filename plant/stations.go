package plant

import (
	"fmt"
	"math"
	"slices"
)

// The first unit keeps the original save key. Further units and replacements
// have never-reused serials. The recipe continues to name the capability.
func (a Asset) key() string {
	if a.Unit != "" {
		return a.Unit
	}
	return a.Kind
}
func (j *Job) station(i int) string {
	if name := j.Operations[i].Station; name != "" {
		return name
	}
	return j.Recipe.Steps[i].Tool
}
func (w *World) canRoute(tool string) bool {
	for _, a := range w.Site.Layout {
		if a.Kind == tool && a.State == "Live" && !slices.Contains(w.Portfolio.Retiring, a.key()) {
			return true
		}
	}
	return false
}

// Prefer a free live unit with the right setup, then lower wear. Layout
// order breaks ties. A draining last unit may still finish promised work.
func (w *World) dispatchStation(tool, product string, busy map[string]string, available map[string]bool, staging map[string]*Operation) string {
	var chosen string
	best := math.MaxInt
	for i := range w.Site.Layout {
		a := &w.Site.Layout[i]
		if a.Kind != tool || a.State != "Live" || a.RepairLeft > 0 || w.superseded(a) {
			continue
		}
		key := a.key()
		occupied := busy[key] != "" || a.OutputLot != 0
		if !available[key] || (occupied && w.Factory == nil) || staging[key] != nil {
			continue
		}
		if slices.Contains(w.Portfolio.Retiring, key) && w.canRoute(tool) {
			continue
		}
		score := a.Wear
		if w.Factory != nil && a.ServiceAt > 0 && 5*a.Wear >= 4*a.ServiceAt {
			score += 200
		}
		// One independent staging slot can prepare the next run while a cycle finishes.
		if occupied {
			score += 10000
		}
		if last := w.Market.Last[key]; last != "" && last != product {
			score += 100
		}
		if score < best {
			best = score
			chosen = key
		}
	}
	return chosen
}

func (a Asset) automatic() bool {
	return (a.Kind == "Assembly" || a.Kind == "Test") && a.Cost > 0 && !a.ManualBench
}
func (w *World) superseded(bench *Asset) bool {
	if bench.automatic() || bench.Kind != "Assembly" && bench.Kind != "Test" {
		return false
	}
	for _, a := range w.Site.Layout {
		if a.Kind == bench.Kind && a.State == "Live" && a.automatic() && !slices.Contains(w.Portfolio.Retiring, a.key()) {
			return true
		}
	}
	return false
}

func (w *World) occupied(key string) bool {
	for i := range w.Market.Jobs {
		j := &w.Market.Jobs[i]
		if j.Ready > 0 || j.Cancelled {
			continue
		}
		for k, op := range j.Operations {
			if (op.End > 0 || op.Station != "") && op.Output == 0 && j.station(k) == key {
				return true
			}
		}
	}
	return false
}

// Retain the worker already doing each job. Hands freed by automation go
// back into the pool before an operator can be hired for another station.
func (w *World) staffWorkshop(recruit bool) bool {
	if len(w.People) < 10 || w.OffShift {
		return false
	}
	tools := w.Portfolio.Tools
	required := make([]string, 0, len(tools))
	for _, key := range tools {
		a := w.Site.asset(key)
		if a == nil || a.automatic() || w.superseded(a) && !w.occupied(key) {
			continue
		}
		required = append(required, key)
	}
	for i := 10; i < len(w.People); i++ {
		if !w.People[i].Specialist && !slices.Contains(required, w.People[i].Role) {
			w.People[i].Role = "Workshop relief"
		}
	}
	staffed := true
	for _, key := range required {
		credential := trade(w.Site.asset(key).Kind)
		idx := slices.IndexFunc(w.People[10:], func(p Person) bool { return p.Role == key && p.qualified(credential) })
		if idx < 0 {
			idx = slices.IndexFunc(w.People[10:], func(p Person) bool { return p.Role == "Workshop relief" && p.qualified(credential) })
			if idx < 0 {
				if !recruit || w.Time%10 != 0 {
					staffed = false
					continue
				}
				w.Site.Credit.protect(w.Cash-w.Site.Reserved, 2500, w.pay)
				w.pay("Skilled recruitment", -2500)
				idx = len(w.People) - 10
				w.People = append(w.People, Person{ID: len(w.People) + 1, Trade: credential, Name: fmt.Sprintf("Operator %02d", idx+1), X: 1, Z: 9})
			}
			w.People[10+idx].Role = key
		}
	}
	w.selectTraining()
	for i := 10; i < len(w.People); i++ {
		if w.onBreak(i) {
			continue
		}
		op := &w.People[i]
		a := w.Site.asset(op.Role)
		if op.Role == "Workshop relief" {
			a = w.Site.asset("Receiving")
			if op.MentorID > 0 {
				a = w.Site.asset(w.People[op.MentorID-1].Role)
			}
		}
		if a != nil && w.walk(op, a.Port) && op.Duty == "Walk to station" {
			op.Duty = "Available"
		}
	}
	w.study()
	return staffed
}

// Distinguish transport and changeover from productive time and queued work.
func (w *World) machineOffers() []MachineOffer {
	offers := w.machinesForSale()
	byTool := map[string]*MachineOffer{}
	for i := range offers {
		byTool[offers[i].Tool] = &offers[i]
	}
	for _, j := range w.Market.Jobs {
		if !j.Released || j.Ready > 0 || j.Cancelled {
			continue
		}
		for i, op := range j.Operations {
			step := j.Recipe.Steps[i]
			o := byTool[step.Tool]
			if o == nil || op.Output > 0 {
				continue
			}
			if op.End != 0 {
				if !op.Suspended {
					if op.SetupLeft > 0 {
						o.Changing++
					} else {
						o.Running++
					}
				}
			} else if op.Station != "" && !w.supplied(&op) {
				o.Feeding++
			} else if op.Station != "" && w.supplied(&op) || op.Station == "" && w.Market.materials(j.ID, step.Needs) != nil {
				o.Waiting++
			}
		}
	}
	return offers
}
