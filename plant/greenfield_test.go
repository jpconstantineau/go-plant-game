package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func TestGreenfield(t *testing.T) {
	s := market(t, "Greenfield")
	w := command(t, s, "Speed", 0)
	if len(w.Site.Layout) != 0 || len(w.Portfolio.Tools) != 0 || len(w.Portfolio.Selected) != 0 {
		t.Fatal("preinstalled", w.Site.Layout)
	}
	build := func(tool string, x, z, turn, n int) error {
		return send(s, plant.Action{Kind: "Build", Tool: tool, X: x, Z: z, Turn: turn, Length: n, Manual: true})
	}
	if build("Aisle", 2, 4, 3, 2) == nil {
		t.Fatal("isolated road")
	}
	if err := build("Aisle", 0, 4, 3, 16); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		k       string
		x, z, r int
	}{{"Receiving", 0, 5, 2}, {"Raw", 2, 5, 2}, {"Cart", 3, 5, 2}, {"Forklift", 8, 5, 2}, {"WIP rack", 5, 5, 2}, {"Finished", 13, 5, 2}, {"Shipping", 15, 5, 2}, {"Manual assembly", 6, 3, 0}, {"Test", 10, 3, 0}, {"Wall", 4, 3, 0}} {
		if err := build(q.k, q.x, q.z, q.r, 1); err != nil {
			t.Fatal(q, err)
		}
	}
	if build("Aisle", 4, 3, 0, 1) == nil || build("Aisle", 5, 5, 0, 1) == nil || build("Aisle", 6, 3, 0, 1) == nil {
		t.Fatal("road through wall, rack or machine")
	}
	w = command(t, s, "Advance", 1800)
	if len(w.Market.Jobs) > 0 {
		t.Fatal("missing dock")
	}
	if err := build("Truck dock", 0, 3, 0, 1); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 7200)
	if len(w.Market.Jobs) == 0 || w.Market.Jobs[0].Depart == 0 || w.Market.Jobs[0].Operations[0].Operator == 0 || w.Market.Jobs[0].StoredAt == 0 {
		t.Fatal("not shipping", w.Time, w.Site.Progress, w.Site.Warning, w.Portfolio.Wait, w.Market.Jobs)
	}
	first := w.Market.Jobs[0]
	if len(first.Operations[1].Moves) == 0 || first.Operations[1].Moves[0].From != "WIP rack" || first.Operations[1].Moves[0].Loaded <= first.Operations[0].End*60 {
		t.Fatal("intermediate skipped WIP rack", first.Operations[1].Moves)
	}
}
