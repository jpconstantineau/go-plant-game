package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"testing"
	"time"
)

func TestShiftReplay(t *testing.T) {
	var reference []plant.Person
	for _, speed := range []int{1, 10, 60} {
		s := plant.Library(t.TempDir())
		v, err := s.Create("Night", "Shell")
		if err != nil {
			t.Fatal(err)
		}
		now := time.Unix(1000, 0)
		plant.Tick(s, now)
		action := plant.Action{ID: v.World.ID, Revision: 0, Kind: "Break", Value: 15}
		v, err = s.Apply(action)
		if err != nil || v.World.BreakMinutes == 15 {
			t.Fatal("draft", err)
		}
		if _, err = s.Apply(action); err == nil {
			t.Fatal("duplicate accepted")
		}
		run := func() {
			t.Helper()
			v, err = s.Apply(plant.Action{ID: v.World.ID, Revision: v.World.Revision, Kind: "Speed", Value: speed})
			if err != nil || v.World.BreakMinutes != 15 {
				t.Fatal("resume", err)
			}
		}
		run()
		for i := 0; i < 15000/speed; i++ {
			now = now.Add(time.Second)
			plant.Tick(s, now)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
		v, err = s.Open(action.ID)
		if err != nil || v.Speed != 0 || v.World.Time != 15000 || v.World.People[0].Duty != "Break" {
			t.Fatal(v, err)
		}
		plant.Tick(s, now)
		run()
		for i := 0; i < 600/speed; i++ {
			now = now.Add(time.Second)
			plant.Tick(s, now)
		}
		plant.Tick(s, now.Add(time.Hour))
		v = s.Snapshot()
		if v.Speed != 0 || v.World.Time != 15600 || v.World.People[0].Duty == "Break" {
			t.Fatal(v)
		}
		if reference != nil && !reflect.DeepEqual(reference, v.World.People) {
			t.Fatal("different history")
		}
		reference = v.World.People
		s.Close()
	}
}
