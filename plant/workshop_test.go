package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"slices"
	"testing"
	"time"
)

// Drive the public clock without issuing a single simulation command.
func runShop(s *plant.Session, minutes int) plant.World {
	start := time.Unix(10, 0)
	plant.Tick(s, start)
	for i := 1; i <= minutes; i++ {
		plant.Tick(s, start.Add(time.Second*time.Duration(i)))
	}
	return s.Snapshot().World
}

func TestWorkshopAlone(t *testing.T) {
	s := market(t, "Workshop")
	w := runShop(s, 360)
	if w.Time != 21600 || len(w.People) < 12 || len(w.Market.Orders) < 3 || w.Market.Orders[0].Received != 1 || w.Market.Orders[1].Qty <= 1 || w.Site.Fleet[0].Trips < 2 || w.Site.Fleet[1].Trips < 2 {
		t.Fatal(w.Time, w.Portfolio, w.Market.Orders)
	}
	if w.Market.Jobs[0].Recipe.Code != "kit" || !w.Market.Jobs[0].Paid || w.Market.Jobs[0].Operations[1].Output == 0 {
		t.Fatal("material and assembly chain")
	}
}
func TestWorkshopBuild(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	if err := send(s, plant.Action{Kind: "Build", Tool: "Saw", X: 2, Z: 3}); err != nil {
		t.Fatal(err)
	}
	w := command(t, s, "Advance", 3600)
	if len(w.Market.Jobs) != 1 || w.Market.Jobs[0].Recipe.Code != "kit" {
		t.Fatal("saw alone enabled a pump")
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 10800)
	seen := map[string]bool{}
	for _, j := range w.Market.Jobs {
		if j.Arrival > 0 && j.Arrival <= 180 {
			seen[j.Recipe.Code] = true
		}
	}
	if !seen["pump"] || !seen["heavy-pump"] || !seen["kit"] || len(seen) != 3 {
		t.Fatal(seen, w.Site.Warning, w.Market.Orders)
	}
	if w.Site.Reserved != 0 || w.Site.Quote != 0 {
		t.Fatal("unpaid machine")
	}
	for _, a := range []plant.Action{{Kind: "Build", Tool: "Saw"}, {Kind: "Build", Tool: "Press", X: 40, Z: 3}, {Kind: "Staff"}, {Kind: "WIP"}, {Kind: "Products", Tool: "drive"}} {
		if send(s, a) == nil {
			t.Fatal("invalid action allowed", a)
		}
	}
}
func TestWorkshopRemoval(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	build := func(tool string) {
		t.Helper()
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	build("Grinder")
	build("Saw")
	w := command(t, s, "Advance", 1200)
	if w.Portfolio.Selected[0] != "pump" || w.Market.Jobs[0].Recipe.Code != "pump" {
		t.Fatal(w.Portfolio, w.Market.Jobs)
	}
	if err := send(s, plant.Action{Kind: "Demolish", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 1500)
	if len(w.Portfolio.Tools) != 4 || w.Portfolio.Selected[0] != "kit" {
		t.Fatal("removed active grinder or kept selling pumps")
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 8100)
	if len(w.Portfolio.Tools) != 3 || w.Market.Orders[0].Received != 1 {
		t.Fatal(w.Portfolio, w.Market.Orders)
	}
	for _, a := range w.Site.Layout {
		if a.Kind == "Grinder" {
			t.Fatal("grinder remained")
		}
	}
	build("Grinder")
	w = command(t, s, "Advance", 15000)
	if len(w.Portfolio.Tools) != 4 || !slices.ContainsFunc(w.Market.Orders, func(o plant.Contract) bool {
		return o.AcceptedAt > 135 && o.Customer == "Standard pump" && o.Received > 0
	}) {
		t.Fatal(w.Portfolio, w.Market.Orders)
	}
}
func TestWorkshopClock(t *testing.T) {
	s := market(t, "Workshop")
	start := time.Unix(1000, 0)
	plant.Tick(s, start)
	plant.Tick(s, start.Add(6*time.Second))
	plant.Tick(s, start.Add(7*time.Second))
	if s.Snapshot().World.Time != 60 {
		t.Fatal("clock gap blocked plant")
	}
	w := s.Snapshot().World
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.Speed != 60 || v.World.Time != w.Time {
		t.Fatal("running workshop should continue without offline earnings", err)
	}
	w = command(t, s, "Speed", 0)
	s.Close()
	v, err = s.Open(w.ID)
	if err != nil || v.Speed != 0 {
		t.Fatal("user pause lost")
	}
	command(t, s, "Speed", 60)
	w = runShop(s, 520)
	if w.Time < 86400 || w.OffShift || s.Snapshot().Speed == 0 {
		t.Fatal("no autonomous next shift", w.Time)
	}
}
func TestWorkshopCongestion(t *testing.T) {
	run := func(rack bool) plant.World {
		s := market(t, "Workshop")
		command(t, s, "Speed", 0)
		for _, tool := range []string{"Saw", "Grinder", "Dispatch rack"} {
			if tool == "Dispatch rack" && !rack {
				continue
			}
			if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
				t.Fatal(err)
			}
		}
		w := command(t, s, "Advance", 5400)
		return w
	}
	narrow, wide := run(false), run(true)
	if narrow.Market.Orders[1].Received != 0 || wide.Market.Orders[1].Received != 1 {
		t.Fatal(narrow.Market.Orders, wide.Market.Orders)
	}
	if wide.Cash >= narrow.Cash {
		t.Fatal("rack should have real up-front cost")
	}
}
func TestWorkshopDemand(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Saw", "Grinder", "Mill", "Wiring", "Calibration"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []int{7200, 14400, 21600, 28800} {
		w := command(t, s, "Advance", n)
		pending := map[string]bool{}
		for _, o := range w.Market.Orders {
			if o.Received == o.Qty {
				continue
			}
			if pending[o.Customer] {
				t.Fatal("sales promised duplicate work with the original still in transit", o.Customer)
			}
			pending[o.Customer] = true
		}
		if n == 28800 {
			codes := map[string]bool{}
			for _, j := range w.Market.Jobs {
				codes[j.Recipe.Code] = true
			}
			if !codes["pump"] || !codes["sealer"] || !codes["labeler"] {
				t.Fatal(codes)
			}
		}
	}
}
func TestWorkshopWear(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, n := range []int{7200, 14400, 21600, 28800} {
		command(t, s, "Advance", n)
	}
	w := s.Snapshot().World
	failures := 0
	for _, a := range w.Site.Layout {
		if a.Kind == "Assembly" {
			failures = a.Failures
		}
		if a.Kind == "Shipping" && a.Failures > 0 {
			t.Fatal("idle assets wore out")
		}
	}
	if failures == 0 || w.Site.Fleet[0].Trips < 5 {
		t.Fatal("no wear or no recovery", failures, w.Market.Orders)
	}
}
func TestWorkshopMaintenance(t *testing.T) {
	run := func(bay bool) (int, int) {
		s := market(t, "Workshop")
		command(t, s, "Speed", 0)
		if bay {
			if err := send(s, plant.Action{Kind: "Build", Tool: "Maintenance bay"}); err != nil {
				t.Fatal(err)
			}
		}
		for _, n := range []int{7200, 14400, 21600, 28800} {
			command(t, s, "Advance", n)
		}
		w := s.Snapshot().World
		down := 0
		for _, a := range w.Site.Layout {
			down += a.DownMinutes
		}
		return down, w.Site.Usage[0]
	}
	slow, idle := run(false)
	fast, draw := run(true)
	t.Logf("without bay %d min, with bay %d min, draw %d to %d", slow, fast, idle, draw)
	if fast == 0 || fast >= slow || draw-idle != 20 {
		t.Fatal(slow, fast, draw, idle)
	}
}
func TestWorkshopCatalog(t *testing.T) {
	for _, product := range plant.Library("").Catalog() {
		s := market(t, "Workshop")
		command(t, s, "Speed", 0)
		for _, step := range product.Recipe.Steps {
			if step.Tool == "Assembly" || step.Tool == "Test" {
				continue
			}
			if err := send(s, plant.Action{Kind: "Build", Tool: step.Tool}); err != nil {
				t.Fatal(err)
			}
		}
		command(t, s, "Advance", 7200)
		command(t, s, "Advance", 14400)
		command(t, s, "Advance", 21600)
		w := command(t, s, "Advance", 28800)
		if !slices.ContainsFunc(w.Market.Jobs, func(j plant.Job) bool {
			return j.Recipe.Code == product.Recipe.Code && j.Arrival > 0 && j.Arrival <= 480
		}) {
			t.Fatal(product.Recipe.Code, w.Portfolio, w.Market.Orders)
		}
		s.Close()
	}
}
func TestWorkshopRepairReplay(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, n := range []int{7200, 14400} {
		command(t, s, "Advance", n)
	}
	var w plant.World
	for t0 := 14520; t0 <= 28800; t0 += 120 {
		w = command(t, s, "Advance", t0)
		if slices.ContainsFunc(w.Site.Layout, func(a plant.Asset) bool { return a.RepairLeft > 0 }) {
			break
		}
	}
	if w.Time >= 28800 {
		t.Fatal("no interruption observed")
	}
	id, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	finish := func() plant.World {
		for n := w.Time + 7200; n < 28800; n += 7200 {
			command(t, s, "Advance", n)
		}
		return command(t, s, "Advance", 28800)
	}
	a := finish()
	s.Close()
	if _, err = s.Open(id); err != nil {
		t.Fatal(err)
	}
	b := finish()
	if a.Cash != b.Cash || !slices.Equal(a.Site.Layout, b.Site.Layout) || !slices.Equal(a.Site.Ledger, b.Site.Ledger) {
		t.Fatal("changed wear or charged parts twice after restore")
	}
}

func TestWorkshopLongRun(t *testing.T) {
	s := market(t, "Workshop")
	for _, tool := range []string{"Saw", "Grinder", "Dispatch rack", "Maintenance bay"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Unix(9000, 0)
	plant.Tick(s, start)
	previous := 0
	for i := 1; i <= 3*496; i++ {
		plant.Tick(s, start.Add(time.Duration(i)*time.Second))
		if i == 100 {
			if err := send(s, plant.Action{Kind: "Build", Tool: "East hall"}); err != nil {
				t.Fatal(err)
			}
		}
		if i == 160 {
			if err := send(s, plant.Action{Kind: "Build", Tool: "Press", X: 25, Z: 3}); err != nil {
				t.Fatal(err)
			}
		}
		if i%496 == 0 {
			v := s.Snapshot()
			w := v.World
			shipped, misses, faults := 0, 0, 0
			for _, j := range w.Market.Jobs {
				if j.Depart > 0 {
					shipped++
				}
			}
			for _, o := range w.Market.Orders {
				if o.Missed {
					misses++
				}
			}
			for _, a := range w.Site.Layout {
				faults += a.Failures
			}
			t.Logf("day %d · cumulative shipments %d · late orders %d · faults %d · cash %.2f", i/496, shipped, misses, faults, float64(w.Cash)/100)
			if v.Speed != 60 || w.Time != i/496*86400 || !w.Site.Extended || w.Site.Supply[0] != 140 || shipped <= previous || !slices.Contains(w.Portfolio.Tools, "Press") {
				t.Fatal(w.Time, w.Site.Progress, w.Site.Warning, v.SaveError)
			}
			previous = shipped
		}
	}
}
