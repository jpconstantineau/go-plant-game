package plant

import (
	"fmt"
	"slices"
)

// Only uncommitted dispatch choices compete. A winning bid cannot steal
// a staged lot, interrupt a cycle or bypass the physical start checks.
func (w *World) productionQueue(t int) []int {
	q := w.queue()
	if w.Factory == nil || len(q) < 2 {
		return q
	}
	f, m := w.Factory, w.Market
	flow := w.Site.asset("Kanban board") != nil
	type bid struct {
		score  int
		reason string
	}
	bids := make([]bid, len(q))
	first := -1
	for _, i := range q {
		j := &m.Jobs[i]
		if !j.Released || j.Cancelled || j.Ready != 0 || j.Order == 0 {
			continue
		}
		o := m.Orders[j.Order-1]
		for k, op := range j.Operations {
			if op.Output > 0 || op.Start > 0 || op.Station != "" {
				continue
			}
			step := j.Recipe.Steps[k]
			if m.materials(j.ID, step.Needs) == nil {
				continue
			}
			if first < 0 {
				first = i
			}
			b := bid{1, "Keep a station busy"}
			if j.units() > 1 {
				b = bid{4, "Spread setup over more units"}
			}
			for key, last := range m.Last {
				if last == fixture(j.Recipe, step) {
					if a := w.Site.asset(key); a != nil && a.Kind == step.Tool {
						b = bid{8, "Keep the current setup"}
						break
					}
				}
			}
			if j.ID == f.Promoted {
				b.score += 5
				b.reason = "Expedite tight order"
			}
			if flow || o.Due-t <= 15 {
				b = bid{10000 + t - o.Due, "Protect shipment time"}
			}
			if b.score > bids[i].score {
				bids[i] = b
			}
		}
	}
	if first < 0 {
		return q
	}
	slices.SortStableFunc(q, func(a, b int) int { return bids[b].score - bids[a].score })
	winner := q[0]
	if winner != first {
		choice := fmt.Sprintf("%s · #%d ahead of #%d", bids[winner].reason, winner+1, first+1)
		if choice != f.Decision {
			f.Conflicts++
			if bids[winner].score >= 100 {
				f.Rushes++
			} else {
				f.Campaigns++
			}
			f.Decision = choice
		}
	}
	return q
}
