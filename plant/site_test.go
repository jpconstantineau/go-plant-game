package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func shell(t *testing.T) *plant.Session {
	s := plant.Library(t.TempDir())
	if _, err := s.Create("Riverside", "Shell"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func send(s *plant.Session, a plant.Action) error {
	w := s.Snapshot().World
	a.ID = w.ID
	a.Revision = w.Revision
	_, err := s.Apply(a)
	return err
}
func command(t *testing.T, s *plant.Session, k string, n int) plant.World {
	t.Helper()
	if err := send(s, plant.Action{Kind: k, Value: n}); err != nil {
		t.Fatal(err)
	}
	return s.Snapshot().World
}
func TestRecruitment(t *testing.T) {
	s := shell(t)
	before := command(t, s, "Staff", 1)
	if len(before.People) != 1 {
		t.Fatal("hired while paused")
	}
	w := command(t, s, "Advance", 60)
	if len(w.Site.Hires) != 1 || w.Cash+w.Site.Payroll != before.Cash-2500 || len(w.People) != 1 {
		t.Fatal(w)
	}
	w = command(t, s, "Advance", 120)
	if len(w.People) != 2 || w.People[1].Role != "Installer" || len(w.Site.Hires) > 0 {
		t.Fatal(w)
	}
	w = command(t, s, "Advance", 180)
	if len(w.People) != 2 {
		t.Fatal("duplicate hire")
	}
}
func TestDraft(t *testing.T) {
	s := shell(t)
	w := command(t, s, "Template", 0)
	if w.Site.Quote != 620000 || w.Cash != 1209400 || w.Site.Reserved != 0 {
		t.Fatal(w.Site.Quote)
	}
	if err := send(s, plant.Action{Kind: "Place", Tool: "Saw", X: 4, Z: 3}); err == nil {
		t.Fatal("overlap accepted")
	}
	if err := send(s, plant.Action{Kind: "Place", Tool: "Saw", X: 8, Z: 39}); err == nil {
		t.Fatal("off-floor port")
	}
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.World.Site.Quote != 620000 {
		t.Fatal(err)
	}
	command(t, s, "Clear", 0)
	if err = send(s, plant.Action{Kind: "Place", Tool: "Saw", X: 9, Z: 3, Value: 1}); err != nil {
		t.Fatal(err)
	}
	if err = send(s, plant.Action{Kind: "Approve"}); err == nil {
		t.Fatal("disconnected")
	}
	if command(t, s, "Clear", 0).Cash != 1209400 {
		t.Fatal("charged draft")
	}
}
func TestInstall(t *testing.T) {
	s := shell(t)
	command(t, s, "Template", 0)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 20)
	if w.Site.Reserved != 620000 || w.Cash != 1209400 || w.Site.Progress != "" {
		t.Fatal(w.Site.Reserved, w.Site.Progress)
	}
	command(t, s, "Staff", 1)
	w = command(t, s, "Advance", 170)
	if w.Site.Progress == "" || w.Site.Reserved <= 0 || w.Cash+w.Site.Payroll-w.Site.Reserved != 586900 {
		t.Fatal("installation", w.Site.Progress)
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 1100)
	if w.Site.Reserved != 0 || w.Cash+w.Site.Payroll != 586900 || w.Site.Layout[32].State != "Live" {
		t.Fatal(w.Cash, w.Site.Progress)
	}
}
func built(t *testing.T) *plant.Session {
	s := shell(t)
	command(t, s, "Template", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	command(t, s, "Advance", 1050)
	return s
}
func TestStores(t *testing.T) {
	s := built(t)
	w := s.Snapshot().World
	if w.Site.Capacity("Raw", "Blank") != 48 || w.Site.Capacity("Finished", "Blank") != 0 || w.Site.Capacity("Receiving", "Seal A") != 36 {
		t.Fatal(w.Site)
	}
	command(t, s, "BayLimit", 10)
	w = command(t, s, "Advance", 1600)
	if w.Site.Truck != 36 || w.Site.Bay != 0 {
		t.Fatal("expected truck queue", w.Site.Truck)
	}
	command(t, s, "BayLimit", 36)
	w = command(t, s, "Advance", 1610)
	if w.Site.Truck != 0 || w.Site.Bay != 36 {
		t.Fatal("expected dock custody")
	}
	if send(s, plant.Action{Kind: "Remove", Tool: "Receiving"}) == nil {
		t.Fatal("removed occupied dock")
	}
	w = command(t, s, "Advance", 1750)
	if w.Site.Bay != 0 || w.Site.Stored+len(w.Site.Fleet)+w.Site.Fleet[0].Trips+w.Site.Fleet[1].Trips != 36 {
		t.Fatal("receipt", w.Site.Bay, w.Site.Stored)
	}
}
func TestPower(t *testing.T) {
	s := built(t)
	w := s.Snapshot().World
	demands := []plant.Load{{Tool: "Grinder", Need: [4]int{60}}, {Tool: "Test", Need: [4]int{30}}, {Tool: "Saw", Need: [4]int{20}}}
	result := w.Site.Allocate(demands)
	if result[0] != "" || result[1] != "" || result[2] != "Electricity capacity" {
		t.Fatal(result)
	}
	w = command(t, s, "Power", 70)
	result = w.Site.Allocate(demands)
	if result[0] != "" || result[1] != "Electricity capacity" {
		t.Fatal(result)
	}
}
func TestFluid(t *testing.T) {
	s := built(t)
	w := command(t, s, "Air", 10)
	d := []plant.Load{{Tool: "Grinder", Need: [4]int{60, 5, 15, 12}}, {Tool: "Test", Need: [4]int{60, 10, 5, 15}}}
	result := w.Site.Allocate(d)
	if result[0] != "Air capacity" || result[1] != "" || w.Site.Usage[0] != 60 {
		t.Fatal(result)
	}
	w = command(t, s, "Waste", 12)
	if w.Site.Allocate(d)[1] != "Waste capacity" {
		t.Fatal("missed waste limit")
	}
	w.Site.Layout[1].State = "Offline"
	if w.Site.Allocate(d)[1] != "Disconnected" {
		t.Fatal("bad path")
	}
	if w.Site.ConsumptionCharge([4]int{3600, 3600, 3600, 3600}) != 21 {
		t.Fatal("unit prices")
	}
}
func TestCart(t *testing.T) {
	s := built(t)
	w := s.Snapshot().World
	// Reach the receiver's completion boundary.
	w = command(t, s, "Advance", w.Site.Arrival+120)
	if len(w.Site.Fleet) < 1 {
		t.Fatal("no cart")
	}
	c := w.Site.Fleet[0]
	if c.Stage != "Approach" || c.Lot == 0 || c.At.X != 3 {
		t.Fatal(c)
	}
	w = command(t, s, "Advance", w.Time+13)
	c = w.Site.Fleet[0]
	if w.Line.Lots[c.Lot-1].Place != "Cart" || c.Stage != "Travel" {
		t.Fatal(c)
	}
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.World.Site.Fleet[0].Lot != c.Lot || v.World.Site.Fleet[0].At != c.At {
		t.Fatal("lost cart", err)
	}
	w = command(t, s, "Advance", w.Time+30)
	if w.Line.Lots[c.Lot-1].Place == "Cart" {
		t.Fatal("not unloaded")
	}
}
func TestCrossing(t *testing.T) {
	for _, lanes := range []int{1, 2} {
		crossing := plant.Crossing{Lanes: lanes}
		if crossing.Reserve(0, 20) != 20 || crossing.Reserve(0, 20) != (3-lanes)*20 {
			t.Fatal(crossing)
		}
	}
	s := built(t)
	w := command(t, s, "Advance", 1700)
	if len(w.Site.Fleet) != 2 || w.Site.Fleet[1].Trips == 0 {
		t.Fatal(w.Site.Fleet)
	}
}
func TestLabor(t *testing.T) {
	s := built(t)
	w := command(t, s, "Advance", 3600)
	p := w.People[2]
	if p.Fatigue == 0 || p.Wages == 0 || p.X != 9 || p.Z != 9 || p.Role != "Saw operator" {
		t.Fatal(p)
	}
	var wages int64
	for _, worker := range w.People {
		wages += worker.Wages
	}
	if wages != w.Site.Payroll {
		t.Fatal("pay mismatch")
	}
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.World.People[2] != p {
		t.Fatal("labor changed", err)
	}
	command(t, s, "Advance", 10800)
	w = command(t, s, "Advance", 14400)
	if w.People[2].Duty != "Break" || w.People[9].Duty == "Break" {
		t.Fatal(w.People)
	}
}
func TestPayment(t *testing.T) {
	s := built(t)
	w := command(t, s, "Advance", 3600)
	if w.Line.Released == 0 || w.Line.Cells[1].Busy == 0 || w.Site.UtilityCost == 0 {
		t.Fatal(w.Line.Cells, w.Site.UtilityCost)
	}
	s.Close()
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	command(t, s, "Advance", 10000)
	w = command(t, s, "Advance", 12000)
	if w.Line.Delivered != 12 || w.Line.Ready != 0 || w.Site.Stored != 0 || w.Line.Late {
		t.Fatal(w.Line.Delivered, w.Line.Cells, w.Site.Fleet, w.Site.Stored)
	}
	expected := int64(1209400-620000-22500-76800+120000) - w.Site.UtilityCost - w.Site.Payroll
	if w.Cash != expected {
		t.Fatal(w.Cash, expected)
	}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestReconnectAfterFailedCommission(t *testing.T) {
	s := shell(t)
	place := func(k string, z int) {
		t.Helper()
		if err := send(s, plant.Action{Kind: "Place", Tool: k, X: 0, Z: z}); err != nil {
			t.Fatal(err)
		}
	}
	place("Aisle", 4)
	place("Saw", 3)
	command(t, s, "Staff", 1)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 250)
	if w.Site.Quote != 60000 || w.Site.Approved {
		t.Fatal("test failure not retained")
	}
	place("Services", 4)
	command(t, s, "Approve", 0)
	w = command(t, s, "Advance", 400)
	if w.Site.Quote != 0 || w.Cash+w.Site.Payroll != 1209400-2500-65000 {
		t.Fatal(w.Cash, w.Site)
	}
}
func TestAssemblyWaitsForPower(t *testing.T) {
	s := built(t)
	w := command(t, s, "Advance", 3600)
	command(t, s, "Power", 0)
	stopped := command(t, s, "Advance", 3720)
	for i, c := range w.Line.Cells {
		if c.Active != 0 && c.End != stopped.Line.Cells[i].End {
			t.Fatal("ran without power")
		}
	}
	command(t, s, "Lanes", 2)
	command(t, s, "Power", 100)
	command(t, s, "Advance", 10200)
	if command(t, s, "Advance", 12000).Line.Delivered != 12 {
		t.Fatal("did not recover")
	}
}
