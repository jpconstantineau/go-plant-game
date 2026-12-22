package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func TestBuiltBay(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	place := func(tool string, x, z int) error { return send(s, plant.Action{Kind: "Build", Tool: tool, X: x, Z: z}) }
	if place("Tank crimper", 8, 8) == nil {
		t.Fatal("accepted disconnected machine")
	}
	before := s.Snapshot().World
	preview, err := s.PreviewBuild(plant.Action{ID: before.ID, Tool: "Production bay", X: 8, Z: 8})
	if err != nil || preview.Cost <= 0 || s.Snapshot().World.Site.Reserved != 0 {
		t.Fatal("preview mutated plant", err)
	}
	if err := place("Production bay", 8, 8); err != nil {
		t.Fatal(err)
	}
	if preview.Cost != s.Snapshot().World.Site.Reserved {
		t.Fatal("price changed")
	}
	if err := place("Tank crimper", 8, 8); err != nil {
		t.Fatal(err)
	}
	if err := place("Leak test", 10, 8); err != nil {
		t.Fatal(err)
	}
	plan := s.Snapshot().World
	if place("Tank crimper", 8, 8) == nil || place("Production bay", 58, 10) == nil || place("Production bay", 8, 8) == nil {
		t.Fatal("overlap or outside hall")
	}
	w := s.Snapshot().World
	if w.Cash != plan.Cash || w.Site.Reserved != plan.Site.Reserved || w.Site.Reserved <= 0 {
		t.Fatal("invalid spending")
	}
	command(t, s, "Advance", 128)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(w.ID); err != nil {
		t.Fatal(err)
	}
	var walked bool
	var installerSteps int
	for sec := 129; sec <= 410; sec += 2 {
		w = command(t, s, "Advance", sec)
		for _, leg := range s.Snapshot().Travel {
			if leg.Worker != 2 {
				continue
			}
			if leg.End <= leg.Start || leg.From.X != leg.To.X && leg.From.Z != leg.To.Z {
				t.Fatal("invalid walk", leg)
			}
			installerSteps++
		}
		if w.People[1].Z > 11 {
			walked = true
			break
		}
	}
	if !walked || installerSteps == 0 {
		t.Fatal("installer never reached new row", walked, installerSteps, w.Time, w.People[1], s.Snapshot().Travel)
	}
	for _, sec := range []int{7200, 14400, 21600} {
		w = command(t, s, "Advance", sec)
		for _, j := range w.Market.Jobs {
			if j.Recipe.Code != "compact-rad" || j.Depart == 0 {
				continue
			}
			for _, i := range []int{1, 2} {
				op := j.Operations[i]
				if len(op.Moves) == 0 || op.Moves[0].Delivered <= op.Moves[0].Loaded || op.Moves[0].Driver == 0 {
					t.Fatal("missing staffed transfer", op)
				}
			}
			for _, a := range w.Site.Layout {
				if a.Kind == "Tank crimper" && a.X == 8 && a.Z == 8 && a.Port.Z == 9 && a.State == "Live" {
					t.Log("radiator shipped at minute", j.Depart)
					return
				}
			}
		}
	}
	t.Fatal("no shipment from selected bay", w.Portfolio.Selected, w.Portfolio.Wait, w.Site.Warning)
}
