package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"slices"
	"testing"
)

func TestFactoryCatalog(t *testing.T) {
	s := market(t, "Factory")
	v := s.Snapshot()
	families := map[string]int{}
	for _, q := range v.Inquiries {
		families[q.Family]++
		if q.Buyer == "" || q.Code == "pump" && !slices.Contains(q.Tools, "Lathe") {
			t.Fatal(q)
		}
	}
	if len(families) != 27 || len(v.Inquiries) != 79 {
		t.Fatal(families)
	}
}
func TestIndustrialDay(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Assembly", "Tank crimper", "Leak test"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	var w plant.World
	for i := 1; i <= 8; i++ {
		w = command(t, s, "Advance", 7200*i)
	}
	f := w.Factory
	t.Logf("orders %d · inspected %d · rejected %d · recounts %d · releases %d · calibrated %d · rush %d · detours %d · turns %d · pad waits %d · tooling %d", len(w.Market.Orders), f.Inspected, f.Rejected, f.Recounts, f.Releases, f.Calibrations, f.Expedites, f.Detours, f.Turns, f.PadWait, f.Regrinds)
	if f.Inspected < 9 || f.Rejected == 0 || f.Recounts == 0 || f.Calibrations == 0 || f.Expedites == 0 || f.Handoffs != 1 || f.Detours == 0 || f.Turns == 0 || f.PadWait == 0 {
		t.Fatal("a department never ran")
	}
	for _, j := range w.Market.Jobs {
		if j.Depart > 0 && (j.ReleaseCheck <= j.Ready || j.Manifest <= j.Loaded || j.Depart < j.Manifest || j.Arrival <= j.Depart) {
			t.Fatal("skipped a physical gate", j.ID)
		}
	}
	if !slices.Contains(w.Portfolio.Selected, "tow-rad") || len(w.Market.Orders) < 3 || w.Market.Jobs[0].Depart == 0 {
		t.Fatal("development or production stalled")
	}
}
func TestCampusProduction(t *testing.T) {
	s := market(t, "Campus")
	command(t, s, "Speed", 0)
	command(t, s, "Advance", 3600)
	peak := 0
	codes := map[string]bool{}
	for _, h := range s.Snapshot().Campus {
		if h.Running > 0 {
			peak++
		}
		for _, code := range h.Processing {
			codes[code] = true
		}
	}
	t.Log("Hour 1", peak, "running halls", len(codes), "different products")
	if peak < 20 || len(codes) < 10 {
		t.Fatal("insufficient product concurrency")
	}
	command(t, s, "Advance", 7200)
	v := s.Snapshot()
	workers, shipped, active := 0, 0, 0
	products := map[string]bool{}
	for _, a := range v.Campus {
		if a.Running > 0 {
			for _, p := range a.Processing {
				products[p] = true
			}
		}
	}
	for _, a := range v.Campus {
		workers += a.OnDuty
		shipped += a.Shipped
		if a.Running > 0 {
			active++
		}
	}
	t.Log(workers, shipped, active, len(products))
	if workers < 2500 || shipped < 50 || active < 20 {
		t.Fail()
	}
	command(t, s, "ViewHall", 117)
	saved := s.Snapshot()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	restored, err := s.Open(saved.World.ID)
	if err != nil || restored.World.Focus != 117 || !reflect.DeepEqual(saved.Campus, restored.Campus) || !reflect.DeepEqual(saved.World.People, restored.World.People) {
		t.Fatal("campus checkpoint", err)
	}
	if s.Snapshot().World.Time != 7200 {
		t.Fatal("hall clock")
	}
}
func TestProductionRoutes(t *testing.T) {
	s := market(t, "Factory")
	seen := map[string]bool{}
	for _, q := range s.Snapshot().Inquiries {
		if seen[q.Family] {
			continue
		}
		seen[q.Family] = true
		if q.Code == "kit" || q.Developing {
			continue
		}
		t.Run(q.Family+"-"+q.Code, func(t *testing.T) {
			t.Parallel()
			shop := market(t, "Factory")
			command(t, shop, "Speed", 0)
			for _, tool := range q.Missing {
				if err := send(shop, plant.Action{Kind: "Build", Tool: tool}); err != nil {
					t.Fatal(tool, err)
				}
			}
			var w plant.World
			shipped := map[string]bool{}
			for i := 1; i <= 20 && len(shipped) < 3; i++ {
				w = command(t, shop, "Advance", i*7200)
				for _, j := range w.Market.Jobs {
					if j.Depart > 0 && j.Recipe.Family == q.Family {
						shipped[j.Recipe.Code] = true
					}
				}
			}
			if len(shipped) < 3 {
				t.Errorf("only shipped %v %v %s %s", shipped, w.Portfolio.Selected, w.Portfolio.Wait, w.Site.Warning)
			}
		})
	}
}
func TestSkillAndReturns(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	var w plant.World
	for i := 1; i <= 20; i++ {
		w = command(t, s, "Advance", i*7200)
	}
	first, best, returned, redelivered := 0, 999, 0, 0
	for _, j := range w.Market.Jobs {
		op := j.Operations[0]
		if op.Output == 0 {
			continue
		}
		if first == 0 {
			first = op.End - op.Start
		}
		// Fewer, larger vendor pallets can push the ninth inspection into day two.
		best = min(best, (op.End-op.Start-op.Rework)/max(1, j.Batch))
	}
	for _, l := range w.Market.Lots {
		if l.Place == "Rejected at supplier" {
			returned++
		}
		if l.Attempt == 1 && l.Place == "Consumed" {
			redelivered++
		}
	}
	t.Log(first, best, returned, redelivered, w.Factory.Expedites)
	if first != 6 || best >= first || returned == 0 || redelivered == 0 {
		t.Fatal("expected quicker assembly and genuine replacement supply")
	}
}
func TestCampusReplay(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	command(t, s, "Lease", 0)
	command(t, s, "ViewHall", 1)
	if err := send(s, plant.Action{Kind: "Build", Tool: "Fabric cutter"}); err != nil {
		t.Fatal(err)
	}
	w := command(t, s, "Advance", 2950)
	copyID, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	command(t, s, "Advance", 7200)
	expected := s.Snapshot()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(copyID); err != nil {
		t.Fatal(err)
	}
	command(t, s, "Advance", 7200)
	actual := s.Snapshot()
	if w.Focus != 1 || !reflect.DeepEqual(actual.Campus, expected.Campus) || !reflect.DeepEqual(actual.World.Market, expected.World.Market) || !reflect.DeepEqual(actual.World.Factory, expected.World.Factory) {
		t.Fatal("branch diverged")
	}
}
func TestCrewReplacement(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	var w plant.World
	for n := 1; n <= 31; n++ {
		w = command(t, s, "Advance", 7200*n)
		for _, person := range w.People {
			if person.AbsentUntil > w.Time && person.Worked > 0 && person.Duty != "Absent · delayed start" {
				t.Fatal("double booked an absence")
			}
		}
	}
	shipped := 0
	for _, j := range w.Market.Jobs {
		if j.Depart > 2*1440 {
			shipped++
		}
	}
	t.Log("crew changes", w.Factory.Handoffs, "replacements", w.Factory.Turnover, "absences", w.Factory.Absences, "day three shipments", shipped)
	if w.Factory.Turnover < 1 || shipped == 0 || w.Factory.RetiredPay == 0 {
		t.Fatal("crew replacement or payroll stalled")
	}
}
func TestAbsenceCoverage(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for _, tool := range []string{"Tank crimper", "Leak test", "Fabric cutter", "Sewing", "Pitch bay", "Packer"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	var w plant.World
	for n := 1; n <= 52; n++ {
		w = command(t, s, "Advance", n*7200)
		if w.Factory.Absences == 0 {
			continue
		}
		for i, p := range w.People {
			if p.AbsentUntil <= w.Time {
				continue
			}
			until := p.AbsentUntil
			w = command(t, s, "Advance", until-1)
			if w.People[i].Worked != p.Worked || w.People[i].Walking {
				t.Fatal("absent worker moved or accrued working time")
			}
			w = command(t, s, "Advance", until+180)
			if w.People[i].Worked <= p.Worked {
				t.Fatal("worker never resumed")
			}
			t.Log("absence covered at minute", until/60)
			return
		}
	}
	t.Fatal("no absence in sampled shifts")
}
