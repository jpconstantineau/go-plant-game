package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Optional large-save integration check. Work only on a private copy.
func TestAtlasMovement(t *testing.T) {
	path := os.Getenv("ATLAS_SAVE")
	if path == "" {
		t.Skip("set ATLAS_SAVE to a closed copy of Atlas Works")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name := filepath.Base(path)
	if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
	s := plant.Library(dir)
	v, err := s.Open(strings.TrimSuffix(name, ".sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if len(v.Campus) != 120 {
		t.Fatal("expected Atlas Works")
	}
	start := v.World.Time
	apply := func(kind string, value int) {
		v, err = s.Apply(plant.Action{ID: v.World.ID, Revision: v.World.Revision, Kind: kind, Value: value})
		if err != nil {
			t.Fatal(err)
		}
	}
	apply("Speed", 0)
	legs, people, vehicles, conflicts, delays := 0, 0, 0, 0, 0
	for time := start + 20; time <= start+240; time += 20 {
		apply("Advance", time)
		for hall := range v.Campus {
			apply("ViewHall", hall)
			w := v.World
			tiles := map[plant.Point]bool{}
			for _, a := range w.Site.Layout {
				if a.Kind == "Aisle" && a.State == "Live" {
					tiles[a.Point] = true
				}
			}
			for _, a := range w.Site.Layout {
				if a.Kind == "Aisle" || a.Kind == "Services" {
					continue
				}
				for x := a.X; x < a.X+a.Width; x++ {
					for z := a.Z; z < a.Z+a.Depth; z++ {
						if tiles[plant.Point{X: x, Z: z}] {
							t.Fatal("asset on route", hall, a)
						}
					}
				}
			}
			posts := map[[3]int]bool{}
			for _, p := range w.People {
				if p.Post > 0 {
					pt := plant.Point{X: p.X / 2, Z: p.Z / 2}
					key := [3]int{pt.X, pt.Z, p.Post}
					if !tiles[pt] || posts[key] {
						t.Fatal("invalid post", hall, time, key)
					}
					posts[key] = true
				}
			}
			f := w.Site.Fleet
			if len(f) != 2 || !tiles[f[0].At] || !tiles[f[1].At] || f[0].At == f[1].At && (f[0].Lane == f[1].Lane || f[0].Yielded || f[1].Yielded) {
				t.Fatal("unsafe fleet", hall, time, f)
			}
			for _, x := range f {
				if x.Reason != "" {
					delays++
				}
			}
			if time == start+240 {
				conflicts += w.Factory.Conflicts
			}
			claims := map[[4]int]int{}
			for i, truck := range f {
				if len(truck.Motion) == 0 {
					continue
				}
				driver := w.People[6+i]
				first := truck.Motion[0]
				if driver.Walking || driver.Role != truck.Kind+" driver" || driver.X/2 != truck.At.X || driver.Z/2 != truck.At.Z || first.From != truck.At || first.Start > time || first.End <= time || first.End != truck.Due || truck.Lot == 0 {
					t.Fatal("unattended or stale movement", hall, time, truck, driver)
				}
				for k, m := range truck.Motion {
					if m.To != truck.Path[k] || !tiles[m.To] || m.End-m.Start < 2 || m.Brake != (k == len(truck.Motion)-1) || m.Loaded != (truck.Stage == "Travel") {
						t.Fatal("invalid runway", hall, time, m)
					}
					for _, p := range w.People {
						at := plant.Point{X: p.X / 2, Z: p.Z / 2}
						if p.Walking && (at == m.From || at == m.To || p.WalkTo == m.From || p.WalkTo == m.To) {
							t.Fatal("pedestrian in reserved path", hall, time, p, m)
						}
					}
				}
			}
			for _, l := range v.Travel {
				if l.End <= time-20 || l.End > time || l.Vehicle == "Transfer belt" {
					continue
				}
				dx, dz := l.From.X-l.To.X, l.From.Z-l.To.Z
				if !tiles[l.From] || !tiles[l.To] || l.End <= l.Start || dx*dx+dz*dz != 1 {
					t.Fatal(hall, time, l)
				}
				lane := 0
				if l.Vehicle != "" {
					vehicles++
					lane = 1 + l.Lane
				} else {
					people++
				}
				for at := l.Start; at < l.End; at++ {
					for _, cell := range []plant.Point{l.From, l.To} {
						k := [4]int{at, cell.X, cell.Z, lane}
						for j := 0; j < 3; j++ {
							if lane != 0 && j != 0 {
								continue
							}
							if id := claims[[4]int{at, cell.X, cell.Z, j}]; id != 0 && id != l.Worker {
								t.Fatal("pedestrian and truck conflict", hall, at, cell, id, l)
							}
						}
						if id := claims[k]; id != 0 && id != l.Worker {
							t.Fatal("same lane or crossing", hall, k, id, l)
						}
						claims[k] = l.Worker
					}
				}
				legs++
			}
		}
	}
	t.Log("120 halls · 1440 hall checks · legs", legs, "foot", people, "vehicle", vehicles, "vehicle delays", delays, "final priority changes", conflicts)
	if vehicles == 0 || people == 0 {
		t.Fatal("idle trial")
	}
}
