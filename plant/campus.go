package plant

import (
	"errors"
	"fmt"
	"slices"
)

type LiveLine struct {
	Product, Tool, Station  string
	Units, Setup, Job, X, Z int
}
type HallSummary struct {
	Lines                                                 []LiveLine `json:",omitempty"`
	Number, Staff, OnDuty, Running, Shipped, Booked, Late int
	Cash                                                  int64
	Products, Processing                                  []string
}

func (w *World) hall(n int) *World {
	if n == 0 {
		return w
	}
	return w.Halls[n-1]
}
func (w *World) projectHall(v *View) {
	for i := 0; i <= len(w.Halls); i++ {
		h := w.hall(i)
		a := HallSummary{Number: i, Staff: len(h.People) + len(h.Factory.Other), Cash: h.Cash, Products: slices.Clone(h.Portfolio.Selected), Booked: len(h.Market.Orders)}
		for _, p := range h.People {
			if p.Duty != "Off shift" && p.Duty != "Break" && p.Duty != "Absent · delayed start" && p.Duty != "Recruiting replacement" {
				a.OnDuty++
			}
		}
		for _, j := range h.Market.Jobs {
			if j.Depart > 0 {
				a.Shipped += j.units()
				continue
			}
			for k, op := range j.Operations {
				if op.Start > 0 && op.Output == 0 && !op.Suspended {
					a.Running++
					if b := h.Site.asset(j.station(k)); b != nil {
						a.Lines = append(a.Lines, LiveLine{Product: j.Recipe.Name, Tool: b.Kind, Station: b.key(), Units: j.units(), Setup: op.SetupLeft, Job: j.ID, X: b.X, Z: b.Z})
					}
					if !slices.Contains(a.Processing, j.Recipe.Code) {
						a.Processing = append(a.Processing, j.Recipe.Code)
					}
				}
			}
		}
		for _, o := range h.Market.Orders {
			if o.Missed && o.Received < o.Qty {
				a.Late++
			}
		}
		v.Campus = append(v.Campus, a)
	}
	v.World = *w.hall(w.Focus)
	v.World.ID, v.World.Revision, v.World.Name, v.World.Focus, v.World.WorkshopSpeed = w.ID, w.Revision, w.Name, w.Focus, w.WorkshopSpeed
	v.World.Halls = nil
}
func (w *World) lease(tools []string) error {
	if len(w.Halls) >= 127 {
		return errors.New("all 128 leases occupied")
	}
	n := len(w.Halls) + 1
	const opening = 1200000
	h := &World{Name: fmt.Sprintf("Hall %d", n+1), Mode: "Workshop", Factory: &Industry{}, Time: w.Time, OffShift: w.OffShift, Cash: opening, Services: w.Services, BreakMinutes: 30, People: []Person{{ID: 1, Name: fmt.Sprintf("Manager %d", n+1), Role: "Manager", X: 1, Z: 9}}, Portfolio: &Portfolio{Vehicle: 2, Staging: 2, Technicians: 1, RepeatPolicy: 2, Estimate: Estimate{Cash: opening, Tools: []string{"Assembly", "Test"}}, Selected: []string{"kit"}}}
	h.Site = newSite(opening)
	h.Site.equip("Shell")
	h.Site.QualitySeed += uint32(n * 31)
	h.Site.Ledger[0].Reason = "Operating transfer"
	h.openWorkshop()
	// Local customer rounds are staggered across the campus.
	h.Factory.FirstReview = w.Time/60 + n*17%35
	at := w.Time/86400*86400 + 57600
	if h.OffShift {
		at += 28800
	}
	h.Events.Schedule(Event{At: at, Phase: Availability})
	h.schedule()
	for _, tool := range tools {
		if err := h.buildWorkshop(Action{Tool: tool}); err != nil {
			return fmt.Errorf("copy %s: %w", tool, err)
		}
	}
	if w.Cash-w.Site.Reserved < opening+100000 {
		return errors.New("main hall needs $12,000 for the new hall plus the $1,000 operating reserve")
	}
	w.pay("Fund "+h.Name, -opening)
	w.Halls = append(w.Halls, h)
	return nil
}
func (w *World) replicate(copyLayout bool) error {
	if w.Factory == nil {
		return errors.New("requires a factory")
	}
	var tools []string
	if copyLayout {
		for _, a := range w.hall(w.Focus).Site.Layout {
			if a.Cost > 0 && a.zone() && !facility(a.Kind) && !a.ManualBench && a.Kind != "Feeder" && a.Kind != "Annex store" {
				tools = append(tools, a.Kind)
			}
		}
	}
	return w.lease(tools)
}
func (w *World) campusStart() error {
	products := factoryProducts()
	for n := 0; n < 120; n++ {
		var tools []string
		for _, s := range products[n%len(routes)*3].Recipe.Steps {
			if s.Tool != "Assembly" && s.Tool != "Test" && !slices.Contains(tools, s.Tool) {
				tools = append(tools, s.Tool)
			}
		}
		if n == 0 {
			for _, tool := range tools {
				if err := w.buildWorkshop(Action{Tool: tool}); err != nil {
					return err
				}
			}
		} else if err := w.lease(tools); err != nil {
			return err
		}
	}
	return nil
}
func (w *World) advanceHalls() {
	for _, h := range w.Halls {
		h.step()
		if w.Time%3600 == 0 {
			surplus := h.Cash - h.Site.Reserved - 1200000
			if surplus > 0 {
				h.pay("Remit surplus", -surplus)
				w.pay(h.Name+" surplus", surplus)
			}
			if short := 300000 + h.Site.Reserved - h.Cash; short > 0 && w.Cash-w.Site.Reserved >= short+100000 {
				w.pay("Support "+h.Name, -short)
				h.pay("Operating transfer", short)
			}
		}
	}
}
