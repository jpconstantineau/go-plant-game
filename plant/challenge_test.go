package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"testing"
)

func finish(t *testing.T, s *plant.Session) plant.World {
	t.Helper()
	w := s.Snapshot().World
	for range 5 {
		if w.Attempt.Scored {
			break
		}
		w = command(t, s, "NextShift", 0)
	}
	if !w.Attempt.Scored || w.Attempt.Due == 0 || w.Attempt.Result == "" {
		t.Fatal(w.Attempt)
	}
	return w
}
func TestRescueReplay(t *testing.T) {
	s := market(t, "Busy")
	w := command(t, s, "Advance", 900)
	other := market(t, "Busy")
	if other.Snapshot().World.Attempt.Seed == w.Attempt.Seed {
		t.Fatal("same seed")
	}
	id, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	a := finish(t, s)
	s.Close()
	v, err := s.Open(id)
	if err != nil || v.Speed != 0 || !reflect.DeepEqual(v.World.Attempt, w.Attempt) {
		t.Fatal(err)
	}
	b := finish(t, s)
	if !reflect.DeepEqual(a.Attempt, b.Attempt) || a.Cash != b.Cash {
		t.Fatal("changed outcome")
	}
	copy, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	v, err = s.Open(copy)
	if err != nil || !v.World.Attempt.Free || v.World.Attempt.Result != a.Attempt.Result || copy == id {
		t.Fatal(err)
	}
}
func TestCapped(t *testing.T) {
	for _, choice := range []int{1, 2} {
		s := market(t, "Busy")
		command(t, s, "Strategy", choice)
		a := finish(t, s).Attempt
		if a.Base.Queue == 0 || (choice == 1) != (a.Result[:6] == "Passed") || a.Shipped < a.Base.Shipped {
			t.Fatal(a.Score, a.Base, a.Result)
		}
	}
}
func TestCohorts(t *testing.T) {
	for choice := range 3 {
		s := market(t, "Kits")
		command(t, s, "Strategy", choice)
		w := command(t, s, "Advance", 90*60)
		id, err := s.Export()
		if err != nil {
			t.Fatal(err)
		}
		a := finish(t, s).Attempt
		if choice == 0 {
			s.Close()
			s.Open(id)
			if !reflect.DeepEqual(a, finish(t, s).Attempt) {
				t.Fatal("pickup changed")
			}
		}
		if a.Due != 3 || (choice == 1) != (a.Timely == 3) || w.Attempt.Status == "" {
			t.Fatal(a.Score)
		}
	}
}
func TestShipmentCash(t *testing.T) {
	for choice := range 3 {
		s := market(t, "Cheap")
		command(t, s, "Strategy", choice)
		w := finish(t, s)
		a := w.Attempt
		if (choice == 1) != (a.Result[:6] == "Passed") || a.Offered != 16 || choice == 0 && (a.Low > 0 || w.Market.Finance.Draws == 0) || choice == 2 && a.Accepted != 12 {
			t.Fatal(a.Score, a.Result)
		}
	}
}
func TestServiceDebt(t *testing.T) {
	s := market(t, "Holiday")
	command(t, s, "Strategy", 1)
	a := s.Snapshot().World.Attempt
	if a.Debt == 0 {
		t.Fatal("missing debt")
	}
	w := command(t, s, "Advance", (a.Draw[0].Repair+1)*60)
	id, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	if w.Attempt.Verify != 2 || w.Attempt.Spares != 0 {
		t.Fatal(w.Attempt)
	}
	result := finish(t, s).Attempt
	s.Close()
	s.Open(id)
	if result.Result[:6] != "Passed" || !reflect.DeepEqual(result, finish(t, s).Attempt) {
		t.Fatal(result.Result)
	}
	if finish(t, market(t, "Holiday")).Attempt.Result[:6] == "Passed" {
		t.Fatal("unserviced")
	}
}
func TestSecondHall(t *testing.T) {
	for choice := range 3 {
		s := market(t, "Second")
		command(t, s, "Strategy", choice)
		w := finish(t, s)
		a := w.Attempt
		if (choice == 1) != (a.Result[:6] == "Passed") || a.Base.Profit <= 0 || choice == 2 && a.Shipped != a.Base.Shipped {
			t.Fatal(a.Result, a.Score, a.Base)
		}
	}
}
