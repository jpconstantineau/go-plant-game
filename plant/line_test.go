package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
	"time"
)

type trial struct {
	*plant.Session
	t   *testing.T
	now time.Time
}

func lineTrial(t *testing.T, mode string) *trial {
	s := plant.Library(t.TempDir())
	_, err := s.Create("River", mode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	r := &trial{s, t, time.Unix(0, 0)}
	r.run()
	return r
}
func (r *trial) run() {
	v := r.Snapshot()
	plant.Tick(r.Session, r.now)
	if _, err := r.Apply(plant.Action{ID: v.World.ID, Revision: v.World.Revision, Kind: "Speed", Value: 60}); err != nil {
		r.t.Fatal(err)
	}
}
func (r *trial) at(minute int) plant.World {
	for n := minute*60 - r.Snapshot().World.Time; n > 0; n -= 60 {
		r.now = r.now.Add(time.Second)
		plant.Tick(r.Session, r.now)
	}
	w := r.Snapshot().World
	if w.Time != minute*60 {
		r.t.Fatal("unexpected pause", w.Time)
	}
	return w
}
func (r *trial) reload() {
	id := r.Snapshot().World.ID
	if err := r.Close(); err != nil {
		r.t.Fatal(err)
	}
	if _, err := r.Open(id); err != nil {
		r.t.Fatal(err)
	}
	r.run()
}
func TestSales(t *testing.T) {
	r := lineTrial(t, "Quote")
	w := r.at(0)
	if w.Cash != 380000 || w.Line.Accepted != 12 || w.Line.Due != 120 || w.Line.Forecast != 120 || w.Line.Declined == "" {
		t.Fatal(w)
	}
	r.reload()
	if r.at(0).Line.Accepted != 12 {
		t.Fatal("accepted twice")
	}
}
func TestBuyer(t *testing.T) {
	r := lineTrial(t, "Delayed")
	w := r.at(1)
	if w.Cash != 303200 || w.Line.OnOrder != 36 || w.Line.ETA != 8 {
		t.Fatal(w.Line)
	}
	r.reload()
	w = r.at(4)
	if w.Line.ETA != 18 || w.Line.Shortage == "" {
		t.Fatal("late supplier")
	}
	if r.at(18).Line.Receiving != 36 {
		t.Fatal("missing unloading")
	}
	r.reload()
	w = r.at(20)
	if len(w.Line.Lots) < 3 || w.Line.Receiving != 0 || w.Line.OnOrder != 0 || w.Cash != 303200 {
		t.Fatal(w.Line)
	}
}
func TestSaw(t *testing.T) {
	l := plant.Line{Lots: []plant.Lot{{ID: 1, Item: "Blank", Qty: 10, Claim: 10, Cost: 12000, Place: "Stores"}}}
	if _, err := l.Split(1, 11); err == nil {
		t.Fatal("overdraw")
	}
	a, err := l.Split(1, 4)
	if err != nil || a != 2 || l.Lots[0].Place != "Retired" || l.Lots[1].Cost != 4800 || l.Lots[2].Qty != 6 || l.Lots[2].Claim != 6 {
		t.Fatal(l)
	}
	if _, err = l.Split(1, 2); err == nil {
		t.Fatal("double issue")
	}
	r := lineTrial(t, "Quote")
	w := r.at(12)
	if w.Line.Cells[0].End != 15 {
		t.Fatal("saw idle")
	}
	r.reload()
	w = r.at(15)
	for _, lot := range w.Line.Lots {
		if lot.Item == "Cut shaft" && lot.Sources[0] == 4 {
			return
		}
	}
	t.Fatal("missing trace", w.Line.Lots)
}
func TestGrinder(t *testing.T) {
	r := lineTrial(t, "Tight")
	w := r.at(30)
	if w.Line.Cells[1].Busy != 14 || w.Line.Cells[1].Starved != 16 {
		t.Fatal(w.Line.Cells)
	}
	// 16–22 and 22–28 consumed two pieces. Third starts at 28.
	w = r.at(42)
	if w.Line.Cells[0].Blocked == 0 || w.Line.Cells[0].Busy+w.Line.Cells[0].Blocked+w.Line.Cells[0].Starved != 42 {
		t.Fatal(w.Line.Cells)
	}
	r.reload()
	w = r.at(90)
	seen := map[int]bool{}
	for _, lot := range w.Line.Lots {
		if lot.Item == "Ground shaft" {
			if seen[lot.Sources[0]] {
				t.Fatal("duplicate")
			}
			seen[lot.Sources[0]] = true
		}
	}
	if len(seen) < 5 {
		t.Fatal("blocked forever")
	}
}
func TestAssembly(t *testing.T) {
	wrong := lineTrial(t, "Grade").at(40)
	if wrong.Line.Cells[2].Reason != "Missing Seal A" || wrong.Line.Cells[2].Busy != 0 {
		t.Fatal(wrong.Line.Cells)
	}
	r := lineTrial(t, "Quote")
	w := r.at(24)
	if w.Line.Cells[2].Active == 0 {
		t.Fatal(w.Line.Cells)
	}
	r.reload()
	w = r.at(28)
	for _, lot := range w.Line.Lots {
		if lot.Item == "Pump" {
			if len(lot.Sources) != 3 || lot.Cost != 6400 {
				t.Fatal(lot)
			}
			for _, id := range []int{1, 2, 3} {
				if !w.Line.Descends(lot.ID, id) {
					t.Fatal("recall", lot, id)
				}
			}
			return
		}
	}
	t.Fatal("missing assembly")
}
func TestInspect(t *testing.T) {
	r := lineTrial(t, "Quote")
	w := r.at(31)
	if w.Line.Cells[3].Active == 0 {
		t.Fatal("test idle")
	}
	r.reload()
	w = r.at(33)
	if w.Line.Ready != 1 || w.Line.WIP() != 5 || w.Cash != 303200 {
		t.Fatal(w.Line.Ready, w.Line.WIP(), w.Cash)
	}
	r.reload()
	if r.at(39).Line.Ready != 2 {
		t.Fatal("missing second pump")
	}
	held := lineTrial(t, "Hold").at(50)
	if held.Line.Ready != 1 || held.Line.Held != 1 || held.Line.Cells[3].Blocked == 0 {
		t.Fatal(held.Line.Cells)
	}
}
func TestShip(t *testing.T) {
	r := lineTrial(t, "Quote")
	before := r.at(79)
	if before.Cash != 285200 || before.Line.Ready != 8 {
		t.Fatal(before.Cash, before.Line.Ready)
	}
	r.reload()
	after := r.at(80)
	if after.Cash != 365200 || after.Line.Ready != 0 || after.Line.Delivered != 8 || len(after.Line.Shipments) != 1 {
		t.Fatal(after.Line)
	}
	r.reload()
	final := r.at(120)
	if final.Cash != 405200 || final.Line.Delivered != 12 || final.Line.Late || len(final.Line.Shipments) != 2 {
		t.Fatal(final.Line)
	}
	r.reload()
	if r.at(121).Cash != 405200 {
		t.Fatal("second receipt")
	}
}
func TestTruck(t *testing.T) {
	for _, tc := range []struct {
		mode              string
		first, last, wait int
	}{
		{"Truck", 10, 89, 132}, {"Paced", 10, 89, 0}, {"FastSaw", 10, 87, 264}, {"FastGrinder", 12, 77, 66}, {"Whole", 0, 89, 132},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			r := lineTrial(t, tc.mode)
			mid := r.at(80)
			if mid.Line.Delivered != tc.first || mid.Cash != int64(285200+10000*tc.first) || mid.Line.Shortfall != 12-tc.first {
				t.Fatal(mid.Line.Delivered, mid.Cash, mid.Line.Shortfall)
			}
			if tc.mode == "Truck" && (mid.Line.Cells[2].Active == 0 || mid.Line.Cells[3].Active == 0) {
				t.Fatal("missing work")
			}
			r.reload()
			end := r.at(120)
			if end.Cash != 405200 || end.Line.ReadyTimes[11] != tc.last || end.Line.GrindingWait != tc.wait || end.Line.Delivered != 12 {
				t.Fatal(end.Cash, end.Line.ReadyTimes, end.Line.GrindingWait)
			}
		})
	}
}
func TestRoute(t *testing.T) {
	w := lineTrial(t, "Hold").at(60)
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, lot := range w.Line.Lots {
		if lot.Place == "Held" && lot.Claim != 0 {
			t.Fatal("held lot still allocated")
		}
	}
	w.Line.Cells[0].Name = "Grinder"
	if w.Validate() == nil {
		t.Fatal("wrong equipment")
	}
}
