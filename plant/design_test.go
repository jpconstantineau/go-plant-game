package plant_test

import (
	"reflect"
	"testing"

	"github.com/jpconstantineau/go-plant-game/plant"
)

func TestDesignedFloor(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	build := func(tool string, x, z, turn, n int) error {
		return send(s, plant.Action{Kind: "Build", Tool: tool, X: x, Z: z, Turn: turn, Length: n, Manual: true})
	}
	if build("Aisle", 7, 8, 0, 2) == nil || build("Production bay", 8, 8, 1, 6) == nil {
		t.Fatal("isolated manual route")
	}
	if err := build("Aisle", 7, 5, 0, 3); err != nil {
		t.Fatal(err)
	}
	if err := build("Production bay", 8, 8, 1, 6); err != nil {
		t.Fatal(err)
	}
	if build("Saw", 8, 8, 3, 0) == nil {
		t.Fatal("machine facing wall")
	}
	if err := build("Saw", 8, 8, 1, 0); err != nil {
		t.Fatal(err)
	}
	if build("Aisle", 8, 11, 1, 1) == nil {
		t.Fatal("aisle through reserved pad")
	}
	if err := build("Aisle", 6, 12, 1, 4); err != nil {
		t.Fatal(err)
	}
	if err := build("Drill", 4, 13, 2, 0); err != nil {
		t.Fatal(err)
	}
	if err := build("Mill", 6, 10, 3, 0); err != nil {
		t.Fatal(err)
	}
	w := command(t, s, "Advance", 1200)
	ports := map[string]plant.Point{"Saw": {7, 8}, "Drill": {4, 12}, "Mill": {7, 10}}
	pads := 0
	for _, a := range w.Site.Layout {
		if a.Bay {
			pads++
		}
		if p, ok := ports[a.Kind]; ok && a.Port == p && a.State == "Live" && (a.Kind != "Saw" || a.Depth == 2 && a.Width == 1) {
			delete(ports, a.Kind)
		}
	}
	if len(ports) != 0 || pads != 6 {
		t.Fatal(ports, pads, w.Site.Warning)
	}
}
func TestLiveHallBoard(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for i := 1; i <= 60; i++ {
		w := command(t, s, "Advance", i*60)
		h := s.Snapshot().Campus[0]
		for _, line := range h.Lines {
			if line.Product != "Seal kit" || line.Units != 1 || w.Market.Jobs[0].Operations[0].Station != line.Station {
				t.Fatal(line)
			}
			return
		}
	}
	t.Fatal("no live machine")
}
func TestQueuedWhileOccupied(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Tank crimper", "Leak test"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 8; i++ {
		w := command(t, s, "Advance", i*7200)
		for _, j := range w.Market.Jobs {
			for _, op := range j.Operations {
				if op.Start == 0 || len(op.Moves) == 0 {
					continue
				}
				for _, k := range w.Market.Jobs {
					for _, prior := range k.Operations {
						if prior.Station != op.Station || prior.Start >= op.Start || prior.Output == 0 {
							continue
						}
						if op.Start < prior.End {
							t.Fatal("overlapping service")
						}
						if op.Moves[len(op.Moves)-1].Delivered < prior.End*60 {
							t.Log("supplied while busy", op.Station, prior.End, op.Start)
							return
						}
					}
				}
			}
		}
	}
	t.Fatal("no prepared inbox behind an occupied machine")
}
func TestBatchTransfers(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Parts rack", "Goods rack", "Tank crimper", "Leak test"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 8; i++ {
		w := command(t, s, "Advance", i*7200)
		for _, j := range w.Market.Jobs {
			if j.Recipe.Code != "compact-rad" || j.Arrival == 0 || j.Arrival*60 > w.Time {
				continue
			}
			if w.Market.Lots[j.Operations[0].Output-1].Qty < 2 {
				continue
			}
			if j.Purchase.Parts != 4 || j.RetrievedAt <= j.StoredAt || w.Market.Orders[j.Order-1].Received < 2 {
				t.Fatal("partial batch", j)
			}
			for k, op := range j.Operations {
				if op.End-op.Start < j.Recipe.Steps[k].Minutes*2 || w.Market.Lots[op.Output-1].Qty != 2 {
					t.Fatal("wrong duration or quantity", op)
				}
				for _, move := range op.Moves {
					if move.Vehicle != "Forklift" || move.Driver != 8 || move.Delivered <= move.Loaded || move.Delivered > op.Start*60 || k > 0 && move.Loaded <= j.Operations[k-1].End*60 {
						t.Fatal("invalid transfer", move)
					}
				}
			}
			t.Log("two radiators arrived", j.Arrival, "minutes", j.Operations[1].Moves)
			return
		}
	}
	t.Fatal("never delivered a two-piece batch")
}
func TestRackTrips(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, a := range []plant.Action{{Tool: "Parts rack", X: 5, Z: 3}, {Tool: "Goods rack", X: 8, Z: 3}, {Tool: "Parts rack", X: 7, Z: 3}} {
		a.Kind = "Build"
		if err := send(s, a); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 7200)
	j := w.Market.Jobs[0]
	if j.Operations[0].Moves[0].From != "Parts rack" || j.StoredAt <= j.Ready*60 || j.RetrievedAt <= j.StoredAt || j.Loaded*60 <= j.RetrievedAt || j.Depart == 0 || j.GoodsBin != "Goods rack" {
		t.Fatal(j)
	}
	for _, p := range w.People {
		if p.Role == "Parts rack" || p.Role == "Goods rack" {
			t.Fatal("hired a machine operator for storage")
		}
	}
}
func TestRackPalletCheckpoint(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, a := range []plant.Action{{Tool: "Production bay", Length: 3, Turn: 1, X: 9, Z: 14}, {Tool: "Parts rack", Turn: 1, X: 9, Z: 14}} {
		a.Kind = "Build"
		if err := send(s, a); err != nil {
			t.Fatal(err)
		}
	}
	for sec := 720; sec < 3600; sec += 4 {
		w := command(t, s, "Advance", sec)
		if len(w.Site.Fleet) < 2 {
			continue
		}
		v := w.Site.Fleet[1]
		if v.Destination != "Store" || v.Stage != "Travel" {
			continue
		}
		claim := w.Market.Lots[v.Lot-1].Claim
		n := 0
		for _, l := range w.Market.Lots {
			if l.Claim == claim {
				if l.Place != "Forklift" {
					t.Fatal("pallet split in transit", l)
				}
				n += l.Qty
			}
		}
		if !v.VerticalDrop {
			t.Fatal("wrong fork clearance on rotated rack")
		}
		if n != 2 || v.End != (plant.Point{8, 14}) {
			t.Fatal(n, v)
		}
		id, err := s.Export()
		if err != nil {
			t.Fatal(err)
		}
		want := command(t, s, "Advance", 7200)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Open(id); err != nil {
			t.Fatal(err)
		}
		got := command(t, s, "Advance", 7200)
		if !reflect.DeepEqual(want.Market, got.Market) || got.Market.Jobs[claim-1].Depart == 0 {
			t.Fatal("replay or shipment failed")
		}
		return
	}
	t.Fatal("no inbound pallet observed")
}

// Keep the same physical network and machines. Change only which pads hold
// stock, then observe real carrier waits and completed customer deliveries.
func TestWarehouseExperiment(t *testing.T) {
	for _, z := range []int{0, 8, 30} {
		s := market(t, "Factory")
		command(t, s, "Speed", 0)
		actions := []plant.Action{
			{Tool: "Tank crimper", X: 4, Z: 3}, {Tool: "Leak test", X: 8, Z: 3},
			{Tool: "Production bay", X: 9, Z: 8, Turn: 1, Length: 2},
			{Tool: "Production bay", X: 9, Z: 30, Turn: 1, Length: 2},
		}
		if z > 0 {
			actions = append(actions, plant.Action{Tool: "Parts rack", Turn: 1, X: 9, Z: z}, plant.Action{Tool: "Goods rack", Turn: 1, X: 9, Z: z + 1})
		}
		for _, a := range actions {
			a.Kind = "Build"
			if err := send(s, a); err != nil {
				t.Fatal(a, err)
			}
		}
		var w plant.World
		for h := 2; h <= 16; h += 2 {
			w = command(t, s, "Advance", h*3600)
		}
		var loaded []int
		trips, blocked, delivered, loads, seconds, viaRack := 0, 0, 0, 0, 0, 0
		for _, a := range w.Site.Layout {
			blocked += a.BlockedSeconds
		}
		for _, v := range w.Site.Fleet {
			trips += v.Trips
		}
		for _, o := range w.Market.Orders {
			delivered += o.Received
		}
		for _, j := range w.Market.Jobs {
			if j.RetrievedAt > 0 {
				viaRack++
			}
			if j.Depart != 0 && z > 0 && j.RetrievedAt <= j.StoredAt {
				t.Fatal("missed warehouse", j.ID, z)
			}
			for _, op := range j.Operations {
				for _, mv := range op.Moves {
					if mv.Driver == 0 || mv.Loaded <= mv.Booked || mv.Delivered <= mv.Loaded {
						t.Fatal(mv)
					}
					if mv.From == "Raw" || mv.From == "Parts rack" {
						loaded = append(loaded, mv.Delivered-mv.Loaded)
					}
					seconds += mv.Delivered - mv.Booked
					loads++
				}
			}
		}
		// Both relief crews must be able to clear the two adjacent turns
		// between the stores. A mutual turn lock used to halt row 8 at five.
		if z == 8 && delivered <= 5 {
			t.Fatal("warehouse turns stalled", w.Site.Fleet)
		}
		if loads == 0 || delivered == 0 || z > 0 && viaRack == 0 {
			t.Fatal("no material flow", z)
		}
		t.Log("parts transfers from pickup to unload", loaded)
		t.Logf("rack row %d, %d trips, %d feeds averaging %.1fs, %d blocked station-seconds, %d rack retrievals, %d units delivered", z, trips, loads, float64(seconds)/float64(loads), blocked, viaRack, delivered)
	}
}
