package plant_test

import (
	"testing"

	"github.com/jpconstantineau/go-plant-game/plant"
)

func newLine(t *testing.T, products string) *plant.Session {
	s := market(t, "Plant:"+products)
	command(t, s, "Template", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	return s
}

func TestRepeatBusiness(t *testing.T) {
	for policy, expected := range []int{1, 2, 4} {
		s := newLine(t, "pump")
		command(t, s, "RepeatPolicy", policy)
		w := command(t, s, "Advance", 7200)
		if w.Market.Orders[0].Received != 1 || s.Snapshot().Outlook[0].Earned != 2 {
			t.Fatal("first delivery")
		}
		w = command(t, s, "Advance", 14400)
		if w.Market.Orders[1].Qty != min(2, expected) {
			t.Fatal(w.Market.Orders)
		}
		command(t, s, "Advance", 21600)
		w = command(t, s, "Advance", 24000)
		if len(w.Market.Orders) < 3 {
			t.Fatal(w.Cash, w.Site.Payroll, w.Market.Orders, s.Snapshot().Outlook)
		}
		if w.Market.Orders[2].Qty != expected || len(w.Market.Jobs) != 1+min(2, expected)+expected {
			t.Fatal(w.Market.Orders)
		}
		command(t, s, "RepeatPolicy", 0)
		if s.Snapshot().World.Market.Orders[2].Qty != expected {
			t.Fatal("rewrote accepted order")
		}
	}
}
func TestDispatchFee(t *testing.T) {
	s := newLine(t, "pump,drive")
	w := command(t, s, "Advance", 7200)
	count := 0
	for _, e := range w.Market.Ledger {
		if e.Reason == "Dispatch setup fee" && e.Cents == 80000 {
			count++
		}
	}
	if count != 1 {
		t.Fatal(w.Market.Ledger)
	}
	s = newLine(t, "pump")
	command(t, s, "Advance", 1800)
	command(t, s, "Vehicle", 0)
	w = command(t, s, "Advance", 7200)
	if w.Observation.Current.Sales != 0 {
		t.Fatal("paid before shipping")
	}
}
func TestNextChange(t *testing.T) {
	s := newLine(t, "pump")
	w := command(t, s, "NextChange", 0)
	if len(w.Market.Orders) != 1 || w.Market.Jobs[0].Depart != 0 {
		t.Fatal(w.Time)
	}
	command(t, s, "RepeatPolicy", 2)
	w = command(t, s, "NextChange", 0)
	if w.Market.Jobs[0].Depart*60 != w.Time || s.Snapshot().Outlook[0].Earned != 1 {
		t.Fatal("dispatch credit is not delivery")
	}
	w = command(t, s, "NextChange", 0)
	if w.Market.Jobs[0].Arrival*60 != w.Time || s.Snapshot().Outlook[0].Qty != 2 {
		t.Fatal(w.Time)
	}
	s.Close()
	v, err := s.Open(w.ID)
	if err != nil || v.Speed != 0 || v.World.Time != w.Time || v.Outlook[0].Qty != 2 {
		t.Fatal("checkpoint lost")
	}
	w = command(t, s, "NextChange", 0)
	if w.Market.Orders[1].Qty != 2 {
		t.Fatal(w.Market.Orders)
	}
	for range 18 {
		w = command(t, s, "NextChange", 0)
		if w.Time >= 86400 {
			break
		}
	}
	if w.Time != 86400 || w.OffShift || len(w.Market.Orders) < 4 || w.Site.Credit.Draws > 0 {
		t.Fatal(w.Time, w.Cash, w.Site.Credit, w.Market.Orders)
	}
	command(t, s, "Speed", 10)
	if send(s, plant.Action{Kind: "NextChange"}) == nil {
		t.Fatal("jump while running")
	}
}
func TestFairBaseline(t *testing.T) {
	for _, mode := range []string{"Busy", "Cheap", "Kits", "Holiday", "Second"} {
		s := market(t, mode)
		w := finish(t, s)
		a := w.Attempt
		if a.History != a.BaseHistory || a.BaseHistory[a.Length-1] != a.Base {
			t.Fatal(mode, a.History, a.BaseHistory)
		}
	}
}

func TestProductSpecificMiss(t *testing.T) {
	s := newLine(t, "pump,heavy-pump")
	command(t, s, "RepeatPolicy", 2)
	command(t, s, "Advance", 7200)
	command(t, s, "Vehicle", 1)
	command(t, s, "Advance", 14400)
	command(t, s, "Advance", 21600)
	w := command(t, s, "Advance", 24000)
	if len(w.Market.Orders) != 6 || w.Market.Orders[4].Qty != 4 || w.Market.Orders[5].Qty != 1 || !w.Market.Orders[3].Missed {
		t.Fatal(w.Market.Orders)
	}
	command(t, s, "Vehicle", 2)
	w = command(t, s, "Advance", 28800)
	if w.Market.Orders[3].Received != 2 || !w.Market.Orders[3].Missed || w.Market.Orders[3].SetupPaid {
		t.Fatal(w.Market.Orders)
	}
}
func TestRepeatStock(t *testing.T) {
	s := newLine(t, "pump")
	command(t, s, "Advance", 1800)
	command(t, s, "Stock", 1)
	command(t, s, "RepeatPolicy", 1)
	command(t, s, "Advance", 7200)
	if o := s.Snapshot().Outlook[0]; o.Prepay != 6400 || o.Qty != 2 {
		t.Fatal(o)
	}
	w := command(t, s, "Advance", 14400)
	if w.Market.Jobs[1].Order != 2 || len(w.Market.Jobs) != 4 {
		t.Fatal("duplicated stock")
	}
	if send(s, plant.Action{Kind: "RepeatPolicy", Value: 3}) == nil {
		t.Fatal("invalid policy")
	}
}
