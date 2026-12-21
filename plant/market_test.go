package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func market(t *testing.T, mode string) *plant.Session {
	s := plant.Library(t.TempDir())
	if _, err := s.Create("Union Works", mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestMixedRun(t *testing.T) {
	s := market(t, "Mixed")
	middle := command(t, s, "Advance", 1800)
	if middle.Market.Load("Grinder") < 16 {
		t.Fatal("missing load")
	}
	s.Close()
	if _, err := s.Open(middle.ID); err != nil {
		t.Fatal(err)
	}
	w := command(t, s, "Advance", 7200)
	m := w.Market
	if len(m.Orders) != 1 || m.Orders[0].Received != 2 || m.Setups == 0 {
		t.Fatal(m.Orders, m.Setups)
	}
	for _, j := range m.Jobs {
		if j.Recipe.Revision != 1 || len(j.Operations) < 4 {
			t.Fatal(j)
		}
		if j.Recipe.Code == "drive" {
			if len(j.Operations[3].Inputs) != 4 || j.Operations[2].End >= j.Operations[1].End {
				t.Fatal(j)
			}
		}
	}
	if w.Cash != 100000-15400+28000 {
		t.Fatal(w.Cash)
	}
}
func TestSupply(t *testing.T) {
	claims := []plant.Need{{ID: 1, Due: 70, Qty: 2}, {ID: 2, Due: 30, Qty: 1}, {ID: 3, Due: 90, Qty: 1, Locked: 1}}
	result := plant.Allocate(claims, 0, 2)
	if result[1].Future != 1 || result[0].Short != 1 {
		t.Fatal(result)
	}
	result = plant.Allocate(result, 1, 1)
	if result[1].Stock != 1 || result[0].Future != 1 || result[2].Locked != 1 {
		t.Fatal(result)
	}
	result = plant.Allocate(result, 1, 1)
	if result[1].Future != 0 || result[0].Short != 1 {
		t.Fatal("duplicate supply")
	}
}
func TestForecast(t *testing.T) {
	s := market(t, "Mixed")
	w := command(t, s, "Advance", 60)
	o := w.Market.Orders[0]
	if o.Quoted != 70 || o.Current != 70 || o.Due != 100 {
		t.Fatal(o)
	}
	if plant.FirstTruck(12, []int{4, 6, 5, 3}, 5, []int{80, 120}, 0) != 120 || plant.FirstTruck(12, []int{4, 5, 5, 3}, 5, []int{80, 120}, 0) != 80 {
		t.Fatal("cold start")
	}
}
func TestRelease(t *testing.T) {
	s := market(t, "Release")
	command(t, s, "WIP", 1)
	command(t, s, "Kit", 1)
	a := command(t, s, "Advance", 300)
	if a.Market.Jobs[0].Released {
		t.Fatal("released before housing")
	}
	command(t, s, "Kit", 0)
	b := command(t, s, "Advance", 420)
	if !b.Market.Jobs[0].Released || b.Market.Jobs[1].Released {
		t.Fatal("staged limit")
	}
	command(t, s, "Stock", 1)
	w := command(t, s, "Advance", 7200)
	if w.Market.WIP() != 0 || len(w.Market.Jobs) != 3 || w.Market.Jobs[2].Ready == 0 {
		t.Fatal(w.Market.Jobs)
	}
}
func TestFleet(t *testing.T) {
	s := market(t, "Fleet")
	command(t, s, "Missing", 1)
	w := command(t, s, "Advance", 108*60)
	if w.Market.Orders[0].Received != 0 || w.Market.Orders[1].Received != 1 {
		t.Fatal(w.Market.Orders)
	}
	w = command(t, s, "Advance", 140*60)
	if w.Market.Orders[0].Received != 5 {
		t.Fatal(w.Market.Orders)
	}
	s = market(t, "Fleet")
	w = command(t, s, "Advance", 110*60)
	if w.Market.Orders[0].Received != 5 {
		t.Fatal("synchronization failed")
	}
}
func TestFee(t *testing.T) {
	s := market(t, "Fleet")
	command(t, s, "Missing", 1)
	w := command(t, s, "Advance", 6060)
	if !w.Market.Orders[0].Missed || w.Market.Orders[1].Missed || w.Market.Repeat != 90 {
		t.Fatal(w.Market.Orders)
	}
	cash := w.Cash
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 8400)
	if w.Cash-cash != 50000 || w.Market.Repeat != 90 {
		t.Fatal("double fee")
	}
}
func TestPacks(t *testing.T) {
	run := func(pack int) plant.World {
		s := market(t, "Packs")
		command(t, s, "Pack", pack)
		command(t, s, "Delay", 1)
		w := command(t, s, "Advance", 1200)
		if w.Market.Buyer.Received == 0 || w.Market.Buyer.Held == 0 {
			t.Fatal("partial inbound")
		}
		s.Close()
		if _, err := s.Open(w.ID); err != nil {
			t.Fatal(err)
		}
		return command(t, s, "Advance", 6000)
	}
	a, b := run(2), run(12)
	if a.Market.Buyer.Freight <= b.Market.Buyer.Freight || a.Market.Buyer.Peak >= b.Market.Buyer.Peak || a.Market.Buyer.Ratio != "" {
		t.Fatal(a.Market.Buyer, b.Market.Buyer)
	}
}
func TestFinance(t *testing.T) {
	s := market(t, "Rescue")
	w := command(t, s, "Advance", 60)
	if w.Cash != 0 || w.Market.Finance.Principal != 24800 || w.Market.Finance.Fees != 1240 {
		t.Fatal(w.Cash, w.Market.Finance)
	}
	w = command(t, s, "Advance", 6600)
	if w.Cash != 94800 || w.Market.Finance.Principal != 840 {
		t.Fatal(w.Cash, w.Market.Finance)
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 13200)
	if w.Cash != 119160 || w.Market.Finance.Draws != 1 {
		t.Fatal(w.Cash, w.Market.Finance)
	}
}
func TestGrowth(t *testing.T) {
	s := market(t, "Growth")
	command(t, s, "Growth", 60)
	w := command(t, s, "Advance", 60)
	if !w.Market.Project.Protected || w.Market.Orders[0].Due != 70 || w.Market.Orders[0].Quoted != 100 {
		t.Fatal(w.Market.Orders, w.Market.Project)
	}
	if send(s, plant.Action{Kind: "Withdraw"}) == nil {
		t.Fatal("withdrawn")
	}
	s.Close()
	s.Open(w.ID)
	w = command(t, s, "Advance", 1800)
	if w.Market.Orders[0].Current <= 100 || w.Market.Orders[0].Due != 70 {
		t.Fatal("slip")
	}
}
func TestCover(t *testing.T) {
	s := market(t, "Cover")
	w := command(t, s, "Advance", 60)
	if w.Market.Project.External != 4 || w.Cash != 80000 {
		t.Fatal(w.Cash, w.Market.Project)
	}
	s.Close()
	s.Open(w.ID)
	w = command(t, s, "Advance", 6000)
	if w.Market.Orders[0].Received != 10 || w.Market.Project.External != 4 {
		t.Fatal(w.Market.Orders)
	}
	s = market(t, "Cover")
	command(t, s, "Vendor", 0)
	w = command(t, s, "Advance", 6000)
	if w.Market.Orders[0].Received != 6 || !w.Market.Orders[0].Missed {
		t.Fatal("free completion")
	}
}
func TestPriority(t *testing.T) {
	for _, tc := range []struct{ fifo, relief, delay, early int }{{0, 0, 0, 1}, {1, 0, 0, 0}, {0, 2, 0, 1}, {0, 0, 2, 0}} {
		s := market(t, "Priority")
		command(t, s, "FIFO", tc.fifo)
		command(t, s, "Relief", tc.relief)
		command(t, s, "CartDelay", tc.delay)
		mid := command(t, s, "Advance", 1020)
		if mid.Market.Trial.Spare != 0 || mid.Market.Trial.Repair != 2 {
			t.Fatal(mid.Market.Trial)
		}
		s.Close()
		s.Open(mid.ID)
		w := command(t, s, "Advance", 1680)
		if int(w.Cash) != 9600+10000*tc.early {
			t.Fatal(tc, w.Cash, w.Market.Trial)
		}
		w = command(t, s, "Advance", 3000)
		if w.Cash != 37600 || w.Market.Orders[0].Missed != (tc.early == 0) || w.Market.Orders[1].Missed || w.Market.Trial.Trips != 4 {
			t.Fatal(tc, w.Cash, w.Market.Orders, w.Market.Trial)
		}
	}
}
func TestOrderForecast(t *testing.T) {
	s := market(t, "Fleet")
	command(t, s, "Missing", 1)
	w := command(t, s, "Advance", 60)
	a, b := w.Market.Orders[0], w.Market.Orders[1]
	if a.Quoted != 100 || a.Current != 130 || b.Current != 100 || b.Refusal != "" {
		t.Fatal(a, b)
	}
}
func TestAssemblyTrip(t *testing.T) {
	for i, n := range []int{3, 1, 3, 0, 0} {
		s := market(t, "Trip")
		command(t, s, "TripPolicy", i)
		w := command(t, s, "Advance", 1500)
		if w.Observation.Current.Completed != n || w.Market.Trial.Trips != 2 {
			t.Fatal(i, w.Observation.Current)
		}
	}
}
func TestMixedCutoff(t *testing.T) {
	for choice := range 3 {
		s := market(t, "Order42")
		command(t, s, "Terms", choice)
		w := command(t, s, "Advance", 1740)
		expected := int64(70000)
		if choice == 2 {
			expected = 50000
		}
		if w.Cash != expected || w.Market.Trial.Remaining != 6 || w.Market.Trial.LaborWait != 3 {
			t.Fatal(w.Cash, w.Market.Trial)
		}
		s.Close()
		if _, err := s.Open(w.ID); err != nil {
			t.Fatal(err)
		}
		w = command(t, s, "Advance", 3600)
		if choice == 1 {
			if w.Cash != 90000 || w.Market.Orders[0].Received != 4 || !w.Market.Orders[0].Missed {
				t.Fatal("missed pickup")
			}
			continue
		}
		if w.Cash != 108000 || w.Market.Orders[0].Received != 5 || w.Market.Trial.PowerWait != 3 || w.Market.Orders[0].Missed {
			t.Fatal(w.Cash, w.Market.Trial)
		}
		if choice == 0 && len(w.Market.Ledger) != 3 {
			t.Fatal("payment count")
		}
	}
}
func TestTwoDelays(t *testing.T) {
	s := market(t, "Packs")
	command(t, s, "Delay", 2)
	w := command(t, s, "Advance", 5*60)
	if w.Market.Buyer.ETA != 18 {
		t.Fatal(w.Market.Buyer.ETA)
	}
	cash := w.Cash
	quantity := w.Market.Buyer.Open
	s.Close()
	s.Open(w.ID)
	w = command(t, s, "Advance", 15*60)
	if w.Cash != cash || w.Market.Buyer.Open != quantity || w.Market.Buyer.ETA != 26 {
		t.Fatal(w.Market.Buyer)
	}
}
