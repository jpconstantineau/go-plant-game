package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"testing"
)

func TestSupplierRoadReplay(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	w := command(t, s, "Advance", 7*60)
	if w.Market.Lots[0].Place != "Supplier truck" {
		t.Fatal("no physical carrier", w.Market.Lots[0])
	}
	id, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	a := command(t, s, "Advance", 3600)
	s.Close()
	if _, err = s.Open(id); err != nil {
		t.Fatal(err)
	}
	b := command(t, s, "Advance", 3600)
	if !reflect.DeepEqual(a.Market, b.Market) || a.Cash != b.Cash || a.Market.Jobs[0].Depart == 0 {
		t.Fatal("inbound shipment lost or repeated")
	}
}

func TestTruckAndDockExclusivity(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay")
	for n := 7200; n <= 28800; n += 7200 {
		command(t, s, "Advance", n)
	}
	w := s.Snapshot().World
	seen := map[int]bool{}
	trucks := map[string]int{}
	queued := false
	verify := func(q plant.KitOrder) {
		if q.Received == 0 || q.Loading < q.Finish || q.Depart <= q.Loading || q.Gate <= q.Depart || q.Gate > q.Unload || q.Unload+1 != q.Received || q.Return <= q.Received || q.Parts > 6 || q.Truck == "" {
			t.Fatal(q)
		}
		if q.Loading < trucks[q.Truck] || seen[q.Unload] || q.Unload >= 240 && q.Unload < 270 {
			t.Fatal("overlapping trip or closed dock", q)
		}
		seen[q.Unload] = true
		trucks[q.Truck] = q.Return
		queued = queued || q.Loading > q.Finish
	}
	for _, j := range w.Market.Jobs {
		verify(*j.Purchase)
	}
	for _, q := range w.Market.SpareRuns {
		if q.Received > 0 {
			verify(q)
		}
	}
	if !queued || len(w.Market.SpareRuns) == 0 {
		t.Fatal("missing truck queue or spare delivery")
	}
}

func TestWorkshopTraffic(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack")
	var last []plant.Vehicle
	for sec := 170; sec < 1800; sec++ {
		w := command(t, s, "Advance", sec)
		f := w.Site.Fleet
		if len(f) < 2 {
			continue
		}
		if f[0].At == f[1].At && (f[0].Lane == f[1].Lane || f[0].Yielded || f[1].Yielded) {
			t.Fatal("lane collision", sec, f)
		}
		if len(last) > 0 && last[0].Lane == last[1].Lane && last[0].At == f[1].At && last[1].At == f[0].At {
			t.Fatal("head-on swap", sec)
		}
		edges := map[[2]plant.Point]bool{}
		for _, p := range w.People {
			if p.Walking {
				edge := [2]plant.Point{{X: p.X / 2, Z: p.Z / 2}, p.WalkTo}
				if edges[edge] {
					t.Fatal("pedestrians sharing a segment", sec, edge)
				}
				edges[edge] = true
			}
		}
		last = f
	}
	if last[0].PassingSeconds+last[1].PassingSeconds == 0 {
		t.Fatal("no conflict")
	}
	shift := command(t, s, "Advance", 7200)
	if shift.Site.Fleet[0].PassingSeconds+shift.Site.Fleet[1].PassingSeconds <= 6 {
		t.Fatal("no slowdown after first lane change")
	}
	if shift.Market.Orders[0].Received == 0 {
		t.Fatal("traffic did not clear")
	}
}

// Hiring notices, the payroll roster and the posts on the floor must agree.
func TestWorkshopRoster(t *testing.T) {
	s := physicalShop(t)
	w := s.Snapshot().World
	want := []string{"Installer", "Technician", "Buyer", "Sales", "Planner", "Cart driver", "Forklift driver", "Receiver", "Relief operator"}
	for i, h := range w.Site.Hires {
		if h.Role != want[i] {
			t.Fatalf("advertised %q for %s", h.Role, want[i])
		}
	}
	if len(w.Site.Hires) != len(want) {
		t.Fatal("missing recruitment")
	}
	w = command(t, s, "Advance", 600)
	for i, r := range want {
		if w.People[i+1].Role != r {
			t.Fatal(r)
		}
	}
	offers := s.Snapshot().Machines
	if len(offers) != 25 {
		t.Fatal("expected 22 process types and 3 support purchases", len(offers))
	}
}

func TestEndOfShift(t *testing.T) {
	// The shuttle gets the last kit to Calibration within the 30-minute
	// finish window. With vehicle-only supply this cycle now misses it.
	s := physicalShop(t, "Mill", "Wiring", "Calibration", "Transfer belt")
	for n := 7200; n <= 28800; n += 7200 {
		command(t, s, "Advance", n)
	}
	w := s.Snapshot().World
	after := command(t, s, "Advance", 510*60)
	extra := 0
	for i, p := range after.People {
		seconds := p.Worked - w.People[i].Worked
		if seconds == 0 {
			continue
		}
		if p.Finishing || p.Duty != "Off shift" || seconds > 1800 || p.Overtime != seconds || p.Wages-w.People[i].Wages != int64(seconds)*27*100/3600 {
			t.Fatal(p)
		}
		if p.Role != "Technician" && p.Role != "Calibration" {
			t.Fatal("unauthorized overtime", p)
		}
		extra++
	}
	if extra != 2 {
		t.Fatal("expected operator and supervisor", extra)
	}
	for _, j := range after.Market.Jobs {
		for _, op := range j.Operations {
			if op.Station == "Calibration" && op.End > 480 && op.Output != 0 {
				return
			}
		}
	}
	t.Fatal("crew never completed work")
}

func TestBuyerAlternatives(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay")
	for n := 7200; n <= 93600; n += 7200 {
		command(t, s, "Advance", n)
	}
	w := s.Snapshot().World
	found := false
	for _, o := range w.Market.Orders {
		if o.Customer == "Standard pump" && o.AlternativeFor == "High-duty pump" && o.AcceptedAt >= 1440 {
			found = true
		}
	}
	if !found || w.Market.Orders[5].Customer != "High-duty pump" || w.Market.Orders[5].Received != 4 {
		t.Fatal("missing alternative or modified prior order")
	}
	for _, o := range w.Market.Orders {
		if o.Customer == "High-duty pump" && o.AcceptedAt == 1440 {
			t.Fatal("repeat buyer ignored the quicker standard alternative")
		}
	}
}

func TestPassingReplay(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack")
	for sec := 540; sec < 760; sec++ {
		w := command(t, s, "Advance", sec)
		if sec == 599 && w.Market.Lots[0].Place != "Supplier truck" {
			t.Fatal("unloading completed early", w.Market.Lots[0])
		}
		if !w.Site.Fleet[1].Yielded {
			continue
		}
		if w.Site.Bay != 3 {
			t.Fatal("pallet freed the berth before pickup", sec, w.Site.Bay, w.Site.Fleet, w.Market.Lots)
		}
		id, err := s.Export()
		if err != nil {
			t.Fatal(err)
		}
		a := command(t, s, "Advance", 3600)
		s.Close()
		if _, err = s.Open(id); err != nil {
			t.Fatal(err)
		}
		b := command(t, s, "Advance", 3600)
		if !reflect.DeepEqual(a.Site.Fleet, b.Site.Fleet) || !reflect.DeepEqual(a.People, b.People) || !reflect.DeepEqual(a.Market, b.Market) {
			t.Fatal("changed lane claim or trip after restore")
		}
		return
	}
	t.Fatal("did not exercise parked-vehicle pass")
}
