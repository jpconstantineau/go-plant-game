package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"testing"
)

func TestFoundAndReopen(t *testing.T) {
	dir := t.TempDir()
	s := plant.Library(dir)
	a, err := s.Create("North Works", "Shell")
	if err != nil {
		t.Fatal(err)
	}
	if a.World.Name != "North Works" || a.World.Cash <= 0 || len(a.World.Services) != 4 || a.World.People[0].Role != "Manager" {
		t.Fatal(a.World)
	}
	other := plant.Library(dir)
	if _, err = other.Open(a.World.ID); err == nil {
		t.Fatal("allowed second writer")
	}
	b, err := other.Create("South Works", "Shell")
	if err != nil {
		t.Fatal(err)
	}
	if err = other.Close(); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	saves, err := s.List()
	if err != nil || len(saves) != 2 {
		t.Fatal(err, saves)
	}
	for _, original := range []plant.View{b, a} {
		v, err := s.Open(original.World.ID)
		if err != nil || v.Speed != 0 || !reflect.DeepEqual(v.World, original.World) {
			t.Fatal(err, v)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
