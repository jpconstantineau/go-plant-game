package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"strings"
	"testing"
)

func TestUFlow(t *testing.T)           { uFlow(t, false) }
func TestWidenLoadedTurn(t *testing.T) { uFlow(t, true) }
func uFlow(t *testing.T, tight bool) {
	widened, recovered := false, false
	s := market(t, "Greenfield")
	command(t, s, "Speed", 0)
	build := func(k string, x, z, r, n int) {
		t.Helper()
		if err := send(s, plant.Action{Kind: "Build", Tool: k, X: x, Z: z, Turn: r, Length: n, Manual: true}); err != nil {
			t.Fatal(k, x, z, err)
		}
	}
	build("Aisle", 0, 4, 3, 10)
	corner := plant.Action{Kind: "Build", Tool: "Aisle", X: 10, Z: 4, Length: 1, Narrow: tight}
	if err := send(s, corner); err != nil {
		t.Fatal(err)
	}
	build("Aisle", 10, 5, 0, 3)
	build("Aisle", 9, 7, 1, 10)
	build("Truck dock", 0, 3, 0, 1)
	build("Receiving", 0, 5, 2, 1)
	build("Shipping", 0, 6, 0, 1)
	build("Forklift", 2, 5, 2, 1)
	build("Cart", 4, 6, 0, 1)
	build("Raw", 9, 8, 2, 1)
	build("Manual assembly", 7, 8, 2, 1)
	build("Test", 4, 8, 2, 1)
	build("Finished", 2, 8, 2, 1)
	turns, legs := 0, 0
	for at := 20; at <= 11000; at += 20 {
		w := command(t, s, "Advance", at)
		if len(w.Site.Fleet) == 2 {
			v := w.Site.Fleet[1]
			if strings.Contains(v.Reason, "widen corner") && !widened {
				if !tight || v.At != (plant.Point{X: 9, Z: 4}) || v.Stage != "Travel" || w.Market.Lots[v.Lot-1].Place != "Forklift" {
					t.Fatal("unexpected stop", v)
				}
				held := command(t, s, "Advance", at+10).Site.Fleet[1]
				if held.At != v.At || held.Lot != v.Lot || len(held.Motion) > 0 {
					t.Fatal("drove through tight turn", held)
				}
				corner.Narrow = false
				corner.Widen = true
				if err := send(s, corner); err != nil {
					t.Fatal(err)
				}
				widened = true
			}
			if len(v.Motion) > 0 && v.Motion[0].Loaded && !recovered {
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				opened, err := s.Open(w.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(opened.World.Site.Fleet[1], v) {
					t.Fatal("lost motion on load")
				}
				recovered = true
			}
		}
		for _, l := range s.Snapshot().Travel {
			if l.Vehicle != "Forklift" || l.End <= at-20 || l.End > at {
				continue
			}
			if l.End-l.Start < 2 {
				t.Fatal("instant vehicle move", l)
			}
			legs++
			if l.Loaded && l.Out != (plant.Point{}) && l.To.X == 10 && (l.To.Z == 4 || l.To.Z == 7) {
				turns++
			}
		}
		if len(w.Market.Jobs) > 0 && w.Market.Jobs[0].Depart > 0 {
			t.Log("first departure", w.Market.Jobs[0].Depart, "forklift legs", legs, "corner visits", turns)
			if !recovered || tight != widened || turns < 2 {
				t.Fatal("skipped U")
			}
			return
		}
	}
	w := s.Snapshot().World
	t.Fatal("no shipment", w.Site.Warning, w.Site.Progress, w.Portfolio.Wait, w.Site.Fleet)
}
