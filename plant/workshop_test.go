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
	command(t, s, "Advance", 10800)
	// The second load reaches the customer ten minutes after the 11:00 truck.
	w = command(t, s, "Advance", 11400)
	seen := map[string]bool{}
	for _, j := range w.Market.Jobs {
		if j.Arrival > 0 && j.Arrival <= 190 {
			seen[j.Recipe.Code] = true
		}
	}
	if !seen["pump"] || !seen["heavy-pump"] || !seen["kit"] || len(seen) != 3 {
		t.Fatal(seen, w.Site.Warning, w.Market.Orders)
	}
	if w.Site.Reserved != 0 || w.Site.Quote != 0 {
		t.Fatal("unpaid machine")
	}
	for _, a := range []plant.Action{{Kind: "Build", Tool: "Saw", X: 2, Z: 3}, {Kind: "Build", Tool: "Press", X: 40, Z: 3}, {Kind: "Staff"}, {Kind: "WIP"}, {Kind: "Products", Tool: "drive"}} {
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
	s := physicalShop(t, "Saw", "Grinder", "Dispatch rack")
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
		s := physicalShop(t, "Saw", "Grinder", "Dispatch rack")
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
	skills := map[string]bool{}
	posts := map[string]bool{}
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
			if j.Recipe.Code != product.Recipe.Code || j.Arrival == 0 || j.Arrival > 480 {
				return false
			}
			for i, step := range j.Recipe.Steps {
				op := j.Operations[i]
				if op.Output == 0 || op.Operator <= 0 || w.People[op.Operator-1].Role != op.Station {
					t.Fatal("missing attended step", j.Recipe.Code, step.Tool, op)
				}
				operator := w.People[op.Operator-1]
				if operator.Trade == "" {
					t.Fatal("unqualified operator", operator)
				}
				skills[operator.Trade] = true
				posts[step.Tool] = true
				if !slices.ContainsFunc(w.Site.Layout, func(a plant.Asset) bool {
					return a.Kind == step.Tool && (a.Kind == op.Station || a.Unit == op.Station) && a.State == "Live"
				}) {
					t.Fatal("missing station", step.Tool)
				}
			}
			return true
		}) {
			t.Fatal(product.Recipe.Code, w.Portfolio, w.Market.Orders)
		}
		s.Close()
	}
	if len(skills) != 20 || len(posts) != 22 {
		t.Fatal("incomplete workshop coverage", skills, posts)
	}
}
func TestWorkshopRepairReplay(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder", "Dispatch rack")
	for _, n := range []int{7200, 14400} {
		command(t, s, "Advance", n)
	}
	var w plant.World
	for t0 := 14520; t0 <= 28800; t0 += 120 {
		w = command(t, s, "Advance", t0)
		if slices.ContainsFunc(w.Site.Layout, func(a plant.Asset) bool { return a.RepairLeft > 0 && a.PartIssued && !a.Preventive }) {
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
func TestWorkshopParallel(t *testing.T) {
	run := func(copies int) plant.World {
		s := market(t, "Workshop")
		command(t, s, "Speed", 0)
		for _, tool := range []string{"Saw", "Saw", "Grinder", "Grinder"}[:2+copies] {
			if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
				t.Fatal(err)
			}
		}
		return command(t, s, "Advance", 3600)
	}
	solo, pair := run(1), run(2)
	a, b := pair.Market.Jobs[0].Operations[1], pair.Market.Jobs[1].Operations[1]
	first := solo.Market.Jobs[1].Operations[1]
	t.Log("second job grinding ends", first.End, b.End)
	if a.Station == b.Station || a.Start >= b.End || b.Start >= a.End || a.End == 0 || first.End <= b.End || a.Output == 0 || b.Output == 0 {
		t.Fatal(a, b, first)
	}
}
func TestWorkshopAutomation(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	before := command(t, s, "Advance", 3000)
	if len(before.People) != 12 || before.People[10].Role != "Assembly" {
		t.Fatal(before.People)
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Assembly"}); err != nil {
		t.Fatal(err)
	}
	free := command(t, s, "Advance", 3600)
	if len(free.People) != 12 || free.People[10].Role != "Workshop relief" {
		t.Fatal("automation retained dedicated labor", free.People[10:])
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Saw"}); err != nil {
		t.Fatal(err)
	}
	after := command(t, s, "Advance", 7200)
	if after.People[10].Role != "Saw" || len(after.People) != 12 || after.People[10].ID != before.People[10].ID {
		t.Fatal("did not reuse worker", after.People[10:])
	}
	a, b := after.Market.Jobs[0].Operations[0], after.Market.Jobs[1].Operations[0]
	if a.Station != "Assembly" || b.Station != "Assembly #2" || b.End-b.Start >= a.End-a.Start {
		t.Fatal(a, b)
	}
	if err := send(s, plant.Action{Kind: "Demolish", Tool: "Assembly #2"}); err != nil {
		t.Fatal(err)
	}
	w := command(t, s, "Advance", 14400)
	if !slices.ContainsFunc(w.People, func(w plant.Person) bool { return w.Role == "Assembly" }) {
		t.Fatal("manual fallback not staffed")
	}
}
func TestWorkshopRemoveOne(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Saw", "Saw", "Grinder", "Grinder"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 18*60)
	for minute := 19; minute <= 40 && w.Market.Jobs[1].Operations[1].Station == ""; minute++ {
		w = command(t, s, "Advance", minute*60)
	}
	if w.Market.Jobs[0].Operations[1].Station != "Grinder" || w.Market.Jobs[1].Operations[1].Station != "Grinder #2" {
		t.Fatal(w.Market.Jobs)
	}
	if err := send(s, plant.Action{Kind: "Demolish", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 8100)
	if slices.Contains(w.Portfolio.Tools, "Grinder") || !slices.Contains(w.Portfolio.Tools, "Grinder #2") || !slices.Contains(w.Portfolio.Selected, "pump") {
		t.Fatal(w.Portfolio)
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 8700)
	if !slices.Contains(w.Portfolio.Tools, "Grinder #3") {
		t.Fatal("reused machine name")
	}
}
func TestWorkshopInquiries(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	request := func() plant.Inquiry {
		for _, in := range s.Snapshot().Inquiries {
			if in.Code == "pump" {
				return in
			}
		}
		t.Fatal("missing pump request")
		return plant.Inquiry{}
	}
	first := request()
	if first.Buyer == "" || !slices.Equal(first.Missing, []string{"Saw", "Grinder"}) || first.Quantity != 1 || first.Order != 0 {
		t.Fatal(first)
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Saw"}); err != nil {
		t.Fatal(err)
	}
	command(t, s, "Advance", 1200)
	if !slices.Equal(request().Missing, []string{"Grinder"}) {
		t.Fatal(request())
	}
	if err := send(s, plant.Action{Kind: "Build", Tool: "Grinder"}); err != nil {
		t.Fatal(err)
	}
	if len(request().Missing) != 1 {
		t.Fatal("draft met demand")
	}
	w := command(t, s, "Advance", 1800)
	r := request()
	if len(r.Missing) != 0 || r.Order < 1 || w.Market.Orders[r.Order-1].Buyer != first.Buyer {
		t.Fatal(r)
	}
}
func TestWorkshopQueue(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Saw", "Saw", "Grinder"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	for minute := 12; minute < 45; minute++ {
		command(t, s, "Advance", minute*60)
		for _, o := range s.Snapshot().Machines {
			if o.Tool == "Grinder" && o.Running == 1 && o.Waiting == 1 {
				return
			}
		}
	}
	t.Fatal("ready pump missing from grinder queue")
}
func TestAutomaticTestAndAssembly(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	command(t, s, "Advance", 600)
	for _, tool := range []string{"Assembly", "Test", "Test"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 7200)
	w = command(t, s, "Advance", 14400)
	if len(w.People) != 12 || w.People[10].Role != "Workshop relief" || w.People[11].Role != "Workshop relief" {
		t.Fatal(w.People[10:])
	}
	if w.Market.Orders[1].Received != 2 {
		t.Fatal("automatic final test did not reach dock", w.Market.Orders)
	}
	used := map[string]bool{}
	for _, j := range w.Market.Jobs {
		if j.Depart > 0 {
			used[j.Operations[1].Station] = true
		}
	}
	if !used["Test #2"] || !used["Test #3"] {
		t.Fatal(used)
	}
}

func TestWorkshopSalesRoutes(t *testing.T) {
	// Each new owner builds only the equipment listed by Sales. The crew
	// has to turn the inquiry into a delivery without a product command.
	tested := 0
	for _, q := range market(t, "Workshop").Snapshot().Inquiries {
		if q.Code == "kit" {
			continue
		}
		tested++
		t.Run(q.Code, func(t *testing.T) {
			s := market(t, "Workshop")
			command(t, s, "Speed", 0)
			for _, tool := range append(slices.Clone(q.Missing), "Dispatch rack") {
				if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
					t.Fatal(tool, err)
				}
			}
			var w plant.World
			for minute := 120; minute <= 480; minute += 120 {
				w = command(t, s, "Advance", minute*60)
				for _, o := range w.Market.Orders {
					if o.Customer == q.Product && o.Buyer == q.Buyer && o.Received == q.Quantity {
						t.Log("delivered by minute", minute)
						return
					}
				}
			}
			t.Fatal(q.Product, q.Missing, w.Portfolio.Wait, w.Market.Orders)
		})
	}
	if tested != 20 {
		t.Fatal(tested)
	}
}

func TestWorkshopFinishManualWork(t *testing.T) {
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for minute := 1; minute <= 30; minute++ {
		w := command(t, s, "Advance", minute*60)
		if len(w.Market.Jobs) == 0 || w.Market.Jobs[0].Operations[0].End == 0 {
			continue
		}
		manual := w.Market.Jobs[0].Operations[0]
		if err := send(s, plant.Action{Kind: "Build", Tool: "Assembly"}); err != nil {
			t.Fatal(err)
		}
		w = command(t, s, "Advance", manual.End*60-1)
		if !slices.Contains(w.Portfolio.Tools, "Assembly #2") || w.People[10].Role != "Assembly" {
			t.Fatal("expected both a commissioned cell and a busy hand operator", w.Portfolio.Tools, w.People[10])
		}
		w = command(t, s, "Advance", manual.End*60+5)
		op := w.Market.Jobs[0].Operations[0]
		if op.Station != "Assembly" || op.Output == 0 || w.People[10].Role != "Workshop relief" {
			t.Fatal(op, w.People[10])
		}
		return
	}
	t.Fatal("manual bench never started")
}
