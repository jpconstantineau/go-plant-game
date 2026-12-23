package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"testing"
)

func congestedHall(t *testing.T, board bool) *plant.Session {
	t.Helper()
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	tools := []string{"WIP rack", "Tank crimper", "Leak test", "Wire stripper", "Terminal crimper", "Electrical test", "Assembly", "Test"}
	if board {
		tools = append(tools, "Kanban board")
	}
	for _, tool := range tools {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(tool, err)
		}
	}
	return s
}

func TestSpillCheckpoint(t *testing.T) {
	s := congestedHall(t, false)
	for n := 600; n < 54000; n += 300 {
		w := command(t, s, "Advance", n)
		for _, a := range w.Site.Layout {
			if a.SpillQty == 0 {
				continue
			}
			l := w.Market.Lots[a.SpillLot-1]
			if l.Qty != a.SpillQty || l.Place != "Output · WIP rack" && l.Place != "Reserved" {
				t.Fatal("phantom spill", a, l)
			}
			id, err := s.Export()
			if err != nil {
				t.Fatal(err)
			}
			after := command(t, s, "Advance", n+7200)
			s.Close()
			if _, err = s.Open(id); err != nil {
				t.Fatal(err)
			}
			replay := command(t, s, "Advance", n+7200)
			if !reflect.DeepEqual(after.Market, replay.Market) || !reflect.DeepEqual(after.Site, replay.Site) || !reflect.DeepEqual(after.People, replay.People) {
				t.Fatal("replay diverged")
			}
			t.Log("spill", n, "lot", a.SpillLot, l.Qty, "after", replay.Market.Lots[l.ID-1].Place)
			return
		}
	}
	t.Fatal("expected an aisle pallet")
}
func TestLocalTargets(t *testing.T) {
	for _, board := range []bool{false, true} {
		s := congestedHall(t, board)
		var w plant.World
		for n := 1; n <= 8; n++ {
			w = command(t, s, "Advance", n*7200)
		}
		if w.Factory.SpillSeconds == 0 || w.Factory.NarrowWait == 0 || w.Factory.Manifests < 5 {
			t.Errorf("expected a real spill and recovery")
		}
		t.Log("board", board, "released", w.Market.Limit, len(w.Market.Jobs), "shipments", w.Factory.Manifests, "conflicts", w.Factory.Conflicts, "spill", w.Factory.SpillSeconds, "wait", w.Factory.NarrowWait, "cash", w.Cash)
		if board && w.Market.Limit != 4 || !board && w.Market.Limit != 8 || w.Factory.Manifests == 0 {
			t.Fatal("no production or missing release rule")
		}
	}
}
