package plant

import (
	"fmt"
	"slices"
)

func (s *Site) asset(kind string) *Asset {
	for i := range s.Layout {
		if s.Layout[i].State == "Live" && s.Layout[i].key() == kind {
			return &s.Layout[i]
		}
	}
	return nil
}
func (s *Site) Capacity(kind, item string) int {
	if s.asset(kind) == nil {
		return 0
	}
	switch kind {
	case "Receiving", "Raw":
		if slices.Contains(inputs[:], item) {
			if kind == "Raw" {
				if s.Greenfield {
					return 6
				}
				if s.Extended {
					return 96
				}
				return 48
			}
			return s.BayLimit
		}
	case "Hold", "Finished", "Shipping":
		if item == "Tested pump" {
			return 12
		}
	case "WIP":
		if slices.Contains(route[1:4], item) {
			return 8
		}
	}
	return 0
}
func (w *World) receive() {
	s := w.Site
	if w.Line == nil {
		if w.Time%10 != 0 {
			return
		}
		for _, k := range []string{"Receiving", "Raw", "WIP", "Hold", "Finished", "Shipping", "Saw", "Grinder", "Assembly", "Test", "Cart", "Forklift"} {
			if s.asset(k) == nil {
				s.Status = "Missing " + k
				return
			}
		}
		if len(w.People) < 9 {
			s.Status = "Waiting for line crew"
			return
		}
		if w.Cash-s.Reserved < 76800 {
			s.Status = "Need $768 for inputs"
			return
		}
		l := &Line{Storage: s.Capacity("Finished", "Tested pump"), Buffer: 8, Product: "Standard pump", Customer: "Lake Water", Supplier: "Atlas Components", Requested: 12, Accepted: 12, AcceptedAt: w.Time, Policy: 1, Due: w.Time/60 + 180, Price: 10000, Cycles: [4]int{4, 6, 5, 3}, Pickups: []int{w.Time/60 + 120, w.Time/60 + 170}, Transit: 10}
		for i, k := range equipment {
			l.Cells[i].Name = k
		}
		l.Forecast = l.Pickups[1] + 10
		w.Line = l
		s.Arrival = w.Time + 600
		s.Truck = 36
		w.pay("Prepaid inputs", -76800)
		s.Status = fmt.Sprintf("Inbound · 36 units at %d s", s.Arrival)
	}
	l := w.Line
	if s.Truck > 0 && w.Time >= s.Arrival {
		if s.Truck > s.Capacity("Receiving", "Blank") {
			s.Status = "Truck queued · receiving full"
			return
		}
		s.Bay = s.Truck
		s.Truck = 0
		s.UnloadAt = w.Time + 120
		s.Status = "Unloading · 36 raw slots reserved"
		w.People[8].Duty = "Unload supplier truck"
	}
	if s.Bay > 0 && w.Time >= s.UnloadAt && s.Stored+s.Bay <= s.Capacity("Raw", "Blank") {
		for i, k := range inputs {
			l.add(k, "Stores", 12, 12*costs[i])
		}
		s.Stored += s.Bay
		s.Bay = 0
		s.Status = "Received · all inputs available"
		w.People[8].Duty = "Available"
	}
}
