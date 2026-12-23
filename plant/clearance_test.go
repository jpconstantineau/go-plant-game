package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func TestFactoryRightOfWay(t *testing.T) {
	s := market(t, "Factory")
	command(t, s, "Speed", 0)
	for sec := 120; sec <= 850; sec++ {
		w := command(t, s, "Advance", sec)
		aisles := map[plant.Point]bool{}
		for _, a := range w.Site.Layout {
			if a.Kind == "Aisle" && a.State == "Live" {
				aisles[a.Point] = true
			}
		}
		for _, v := range w.Site.Fleet {
			if !aisles[v.At] {
				t.Fatal("vehicle outside aisle", sec, v)
			}
			if v.Moved == sec {
				dx, dz := v.Previous.X-v.At.X, v.Previous.Z-v.At.Z
				if dx*dx+dz*dz != 1 {
					t.Fatal("skipped cell", v)
				}
			}
		}
		seats := map[[3]int]bool{}
		footprints := map[plant.Point]int{}
		for _, p := range w.People {
			if !p.Walking {
				if p.Post > 0 {
					key := [3]int{p.X, p.Z, p.Post}
					if seats[key] {
						t.Fatal("shared work position", sec, key)
					}
					seats[key] = true
				}
				continue
			}
			start := plant.Point{X: p.X / 2, Z: p.Z / 2}
			for _, cell := range []plant.Point{start, p.WalkTo} {
				if !aisles[cell] {
					t.Fatal("walk outside live aisle", sec, p)
				}
				if id := footprints[cell]; id != 0 {
					t.Fatalf("second %d workers %d and %d both walking through %v", sec, id, p.ID, cell)
				}
				footprints[cell] = p.ID
			}
			for _, v := range w.Site.Fleet {
				if !aisles[v.At] {
					t.Fatal("vehicle off aisle", sec, v)
				}
				if v.Moved == sec && p.NextWalk <= sec+1 && p.Role != v.Kind+" driver" && (v.At == p.WalkTo || v.At == start) {
					t.Fatalf("second %d worker %d walking %v to %v through %s at %v", sec, p.ID, start, p.WalkTo, v.Kind, v.At)
				}
			}
		}
	}
}
