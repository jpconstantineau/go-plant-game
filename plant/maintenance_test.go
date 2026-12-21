package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func worn(t *testing.T, rule string) *plant.Session {
	s := plant.Library(t.TempDir())
	_, err := s.Create("Rebuild", rule)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	command(t, s, "Template", 0)
	command(t, s, "Approve", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Advance", 1400)
	return s
}
func TestFailure(t *testing.T) {
	for _, rule := range []string{"Resume", "Restart", "Scrap"} {
		s := worn(t, rule)
		w := s.Snapshot().World
		if w.Site.Machines[1].Age != 0 {
			t.Fatal("idle wear")
		}
		for n := 1410; n <= 2900; n += 10 {
			w = command(t, s, "Advance", n)
			if w.Site.Machines[1].Faults > 0 {
				break
			}
		}
		m := w.Site.Machines[1]
		if m.Age != 240 || m.Faults != 1 {
			t.Fatal(m)
		}
		if rule == "Scrap" {
			if w.Line.Cells[1].Active != 0 || w.Site.Loss != 1 {
				t.Fatal("bad scrap")
			}
		} else if w.Line.Cells[1].End != map[string]int{"Resume": 120, "Restart": 360}[rule] {
			t.Fatal(rule, w.Line.Cells[1])
		}
	}
}
func TestRepair(t *testing.T) {
	s := worn(t, "Resume")
	command(t, s, "SpareHold", 1)
	w := command(t, s, "Advance", 2700)
	if w.Site.Machines[1].Service != "Await spare" {
		t.Fatal(w.Site.Machines[1])
	}
	command(t, s, "SpareHold", 0)
	w = command(t, s, "Advance", 2750)
	if w.Site.Machines[1].Remaining == 0 || w.Site.Spares != 0 {
		t.Fatal("spare not used")
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 3100)
	if w.Site.Machines[1].Service != "" || w.Site.Machines[1].Checks != 2 || w.Site.Spares != 0 {
		t.Fatal(w.Site.Machines[1])
	}
}
func TestPrevent(t *testing.T) {
	reactive := worn(t, "Resume")
	planned := worn(t, "Resume")
	command(t, planned, "Interval", 180)
	a := command(t, reactive, "Advance", 3000)
	b := command(t, planned, "Advance", 3000)
	if a.Site.Machines[1].Faults != 1 || b.Site.Machines[1].Faults != 0 || b.Site.Machines[1].Planned == 0 {
		t.Fatal(a.Site.Machines, b.Site.Machines)
	}
}
func TestQuality(t *testing.T) {
	s := worn(t, "Defects")
	var w plant.World
	for n := 2100; n < 4000; n += 20 {
		w = command(t, s, "Advance", n)
		if w.Line.Held > 0 {
			break
		}
	}
	if w.Line.Held != 1 {
		t.Fatal("no quality hold")
	}
	id := w.Site.Review
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 6000)
	if w.Site.Reworked < 1 || w.Line.Held != 0 || w.Site.FirstPass >= w.Site.Inspected {
		t.Fatal("bad rework")
	}
	for _, lot := range w.Line.Lots {
		if lot.Item == "Tested pump" && w.Line.Descends(lot.ID, id) && lot.Place != "Reworked" {
			return
		}
	}
	t.Fatal("no rework history")
}
func TestBelt(t *testing.T) {
	b := plant.Conveyor{Slots: [3]int{3, 2, 1}, Seconds: 10}
	if out := b.Tick(true, false); out != 0 || b.Slots[0] != 3 {
		t.Fatal("unloaded into jam")
	}
	if out := b.Tick(true, true); out != 1 || b.Slots != [3]int{0, 3, 2} {
		t.Fatal("jumped a slot", b)
	}
	for i := 0; i < 6; i++ {
		b.Tick(true, true)
	}
	b.Tick(false, true)
	if b.Seconds != 6 {
		t.Fatal("lost progress")
	}
	s := shell(t)
	command(t, s, "Staff", 9)
	command(t, s, "Template", 0)
	command(t, s, "Conveyor", 1)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 1900)
	for w.Site.Belt.Slots == [3]int{} && w.Time < 3500 {
		w = command(t, s, "Advance", w.Time+8)
	}
	if w.Site.Belt.Slots == [3]int{} {
		t.Fatal("no handoff")
	}
	command(t, s, "Power", 0)
	w = command(t, s, "Advance", w.Time+30)
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.World.Site.Belt != w.Site.Belt {
		t.Fatal("lost conveyor", err)
	}
	command(t, s, "Power", 100)
	command(t, s, "Advance", 8500)
	w = command(t, s, "Advance", 12000)
	if w.Line.Delivered != 12 || w.Site.Belt.Moved != 12 {
		t.Fatal(w.Site.Belt, w.Line.Delivered)
	}
}
func TestRelocate(t *testing.T) {
	s := built(t)
	w := command(t, s, "Advance", 3000)
	// move saw into free cells immediately east of the raw store
	move := plant.Action{Kind: "Relocate", Tool: "Saw", X: 1, Z: 3, Value: 0}
	if err := send(s, move); err != nil {
		t.Fatal(err)
	}
	command(t, s, "Cancel", 0)
	if s.Snapshot().World.Site.Relocation != nil {
		t.Fatal("cancel failed")
	}
	move.X = 7
	if send(s, move) == nil {
		t.Fatal("overlap accepted")
	}
	move.X = 1
	if err := send(s, move); err != nil {
		t.Fatal(err)
	}
	before := w.Site.Machines[0].Age
	command(t, s, "Approve", 0)
	w = command(t, s, "Advance", 5000)
	if w.Site.Layout[32].X != 1 || w.Site.Machines[0].Age < before || w.Site.Relocation != nil {
		t.Fatal(w.Site.Layout[32], w.Site.Relocation)
	}
}
func TestHallExpansion(t *testing.T) {
	s := built(t)
	w := command(t, s, "Expand", 0)
	if w.Site.Quote == 0 || w.Site.Capacity("Raw", "Blank") != 48 {
		t.Fatal("early capacity")
	}
	command(t, s, "Approve", 0)
	w = command(t, s, "Advance", 1150)
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 2300)
	if !w.Site.Extended || w.Site.Capacity("Raw", "Blank") != 96 || w.Site.Reserved != 0 {
		t.Fatal(w.Site.Quote, w.Site.Progress)
	}
	if send(s, plant.Action{Kind: "Expand"}) == nil {
		t.Fatal("duplicate expansion")
	}
}
func TestBypass(t *testing.T) {
	s := built(t)
	command(t, s, "Bypass", 0)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 1800)
	if !w.Site.Bypassed {
		t.Fatal("not drained")
	}
	command(t, s, "Advance", 8500)
	w = command(t, s, "Advance", 12000)
	if w.Line.Delivered != 12 {
		t.Fatal(w.Line.Delivered, w.Site.Fleet)
	}
}
