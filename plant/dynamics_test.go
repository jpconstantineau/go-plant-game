package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func TestOutputOccupiedUntilLoaded(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	seen := false
	for minute := 10; minute < 115; minute++ {
		w := command(t, s, "Advance", minute*60)
		for _, j := range w.Market.Jobs {
			for _, op := range j.Operations {
				if op.Output == 0 {
					continue
				}
				place := w.Market.Lots[op.Output-1].Place
				if place != "Output · "+op.Station && place != "Reserved" {
					continue
				}
				seen = true
				for _, other := range w.Market.Jobs {
					if other.ID == j.ID {
						continue
					}
					for _, next := range other.Operations {
						if next.Station == op.Station && (next.Output == 0 || next.End > op.End) {
							t.Fatalf("minute %d: %s accepted job %d with lot %d still at source (%s)", minute, op.Station, other.ID, op.Output, place)
						}
					}
				}
			}
		}
	}
	if !seen || s.Snapshot().World.Market.Orders[0].Received == 0 {
		t.Fatal("missing blockage or recovery")
	}
}

func TestSupplierBurst(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	w := command(t, s, "Advance", 300)
	// Same purchase instant, same supplier. The second kit must wait for
	// production in addition to the four-minute difference in transit.
	if len(w.Market.Lots) < 6 || w.Market.Lots[3].Arrive-w.Market.Lots[0].Arrive <= 4 {
		t.Fatal("no production backlog", w.Market.Lots)
	}
}

func TestSharedPickup(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay")
	paid := false
	for _, n := range []int{7200, 14400, 21600, 28800} {
		w := command(t, s, "Advance", n)
		slots := map[int]int{}
		for _, j := range w.Market.Jobs {
			if j.Depart > 0 {
				slots[j.Depart] += j.Slots
				if slots[j.Depart] > 4 {
					t.Fatal("overbooked truck", slots)
				}
			}
		}
		for _, e := range w.Site.Ledger {
			if e.Reason == "Outbound handling" {
				paid = true
			}
		}
	}
	if !paid {
		t.Fatal("no outbound handling charges")
	}
}

func TestCrossTraining(t *testing.T) {
	s := physicalShop(t)
	command(t, s, "Advance", 600)
	for _, tool := range []string{"Assembly", "Grinder"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 4800)
	if err := send(s, plant.Action{Kind: "Build", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	after := command(t, s, "Advance", 5400)
	if len(after.People) != len(w.People) || after.People[10].Role != "Grinder #2" {
		t.Fatal("no skilled relief after supervised training", len(w.People), len(after.People))
	}
}

func TestWorkshopQualityAndTrust(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay")
	for n := 7200; n < 28800; n += 7200 {
		command(t, s, "Advance", n)
	}
	w := command(t, s, "Advance", 28800)
	affected := 0
	for _, q := range s.Snapshot().Inquiries {
		if q.Buyer == "Brookside Water" {
			if q.Trust >= 60 || q.Order == 0 && q.Quantity != 1 {
				t.Fatal("missing account impact", q)
			}
			affected++
		} else if q.Trust != 100 {
			t.Fatal("unrelated buyer", q)
		}
	}
	if affected != 2 {
		t.Fatal("missing pump inquiries")
	}
	if w.Site.FirstPass >= w.Site.Inspected {
		t.Fatal("all checks passed")
	}
	for n := 36000; n <= 86400; n += 7200 {
		command(t, s, "Advance", n)
	}
	for _, q := range s.Snapshot().Inquiries {
		if q.Buyer == "Brookside Water" && q.Trust <= 52 {
			t.Fatal("account never recovered", q)
		}
	}
	if w.Portfolio.ReworkMinutes == 0 {
		t.Fatal("no rework over a loaded shift")
	}
	for _, j := range w.Market.Jobs {
		for _, op := range j.Operations {
			if op.Output != 0 && len(w.Market.Lots[op.Output-1].Sources) != len(op.Inputs) {
				t.Fatal("lost inputs", op)
			}
		}
	}
}

func TestPoweredTransfer(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder", "Transfer belt")
	w := command(t, s, "Advance", 7200)
	sawMove := false
	for _, j := range w.Market.Jobs {
		for _, op := range j.Operations {
			for _, v := range op.Moves {
				if v.Vehicle != "Transfer belt" {
					continue
				}
				if v.Driver != 0 || v.Loaded <= v.Booked || v.Delivered <= v.Loaded || op.Start*60 < v.Delivered {
					t.Fatal("impossible belt transfer", v, op)
				}
				if v.From == "Saw" && v.To == "Grinder" {
					sawMove = true
				}
			}
		}
	}
	if !sawMove || w.Site.Consumed[1] == 0 || w.Site.Consumed[2] == 0 || w.Market.Orders[0].Received == 0 {
		t.Fatal("missing transfer or utilities", w.Site.Consumed)
	}
}

func TestPreventiveStock(t *testing.T) {
	s := physicalShop(t)
	for n := 7200; n <= 28800; n += 7200 {
		command(t, s, "Advance", n)
	}
	w := s.Snapshot().World
	for _, a := range w.Site.Layout {
		if a.Services > 0 && a.Failures == 0 && w.Site.Spares == 1 && w.Site.SpareDue == 0 {
			return
		}
	}
	t.Fatal("no preventive service and restock", w.Site.Spares, w.Site.SpareDue)
}

func TestOutputReservationReplay(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	for sec := 600; sec < 1800; sec += 4 {
		w := command(t, s, "Advance", sec)
		for _, v := range w.Site.Fleet {
			if v.Stage != "Load" || v.Feed.From != "Saw" {
				continue
			}
			id, err := s.Export()
			if err != nil {
				t.Fatal(err)
			}
			s.Close()
			if _, err = s.Open(id); err != nil {
				t.Fatal(err)
			}
			for _, when := range []int{v.Due - 1, v.Due} {
				if when == sec {
					continue
				}
				next := command(t, s, "Advance", when)
				for _, a := range next.Site.Layout {
					if a.Kind == "Saw" && (when < v.Due) != (a.OutputLot == v.Lot) {
						t.Fatal("incorrect physical release", a, v)
					}
				}
			}
			return
		}
	}
	t.Fatal("never loaded saw output")
}

func TestWorkshopTrainingYieldsToDemand(t *testing.T) {
	s := physicalShop(t)
	command(t, s, "Advance", 260)
	for _, tool := range []string{"Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay", "Assembly", "Transfer belt"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 3600)
	if len(w.Market.Jobs) < 3 {
		t.Fatal("missing pump orders")
	}
	a, b := w.Market.Jobs[1].Operations[1], w.Market.Jobs[2].Operations[1]
	if a.Station == b.Station || a.End <= b.Start || b.End <= a.Start || a.Operator == b.Operator {
		t.Fatal("practice blocked parallel production", a, b)
	}
}

// An occupied dock can propagate back through the test and assembly
// benches. Leave the plant alone while the carrier breaks the queue.
func TestWorkshopBackpressureAndRecovery(t *testing.T) {
	s := physicalShop(t, "Saw", "Saw", "Grinder")
	command(t, s, "Advance", 7200)
	command(t, s, "Advance", 14400)
	var held plant.Asset
	seen := false
	for minute := 245; minute <= 490; minute += 5 {
		w := command(t, s, "Advance", minute*60)
		occupied := 0
		var bench plant.Asset
		for _, a := range w.Site.Layout {
			if a.OutputLot > 0 {
				occupied++
			}
			if a.Kind == "Test" {
				bench = a
			}
		}

		if seen && bench.OutputLot != held.OutputLot {
			if w.Market.Lots[held.OutputLot-1].Place == "Reserved" {
				t.Fatal("reservation cleared a blocked output")
			}
			if w.Market.Lots[held.OutputLot-1].Place == "Delivered" {
				for _, j := range w.Market.Jobs {
					last := j.Operations[len(j.Operations)-1]
					if last.Station == "Test" && last.Output > held.OutputLot {
						return
					}
				}
			}
		}
		if held.OutputLot != 0 && bench.OutputLot == held.OutputLot {
			if bench.Wear != held.Wear || bench.BlockedSeconds-held.BlockedSeconds != 300 {
				t.Fatal("held machine advanced or lost blocked time", held, bench)
			}
			if occupied >= 2 {
				seen = true
			}
		}
		if !seen || held.OutputLot == bench.OutputLot {
			held = bench
		}
	}
	t.Fatal("expected a backed-up test bench, followed by a new output without player action")
}
