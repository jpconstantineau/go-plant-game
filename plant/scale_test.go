package plant_test

import (
	"encoding/json"
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

func TestHall(t *testing.T) {
	s := plant.Library(t.TempDir())
	v, err := s.Create("Hall", "Hall")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if len(v.World.People) != 500 {
		t.Fatal("incorrect staff count")
	}
	var play plant.View
	seconds := 10000
	if filename := os.Getenv("PLAY_STATE"); filename != "" {
		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		if json.Unmarshal(data, &play) != nil || play.World.Time < 120 {
			t.Fatal("playthrough too short")
		}
		seconds = play.World.Time
	}
	now := time.Unix(0, 0)
	plant.Tick(s, now)
	_, err = s.Apply(plant.Action{ID: v.World.ID, Kind: "Speed", Value: 60})
	if err != nil {
		t.Fatal(err)
	}
	for seconds > 0 {
		n := min(seconds, 60)
		now = now.Add((time.Duration(n)*time.Second + 59) / 60)
		plant.Tick(s, now)
		seconds -= n
	}
	w := s.Snapshot().World
	if w.People[499].Changes < 3 || w.People[499].ID != 500 || w.People[499].X == w.People[0].X {
		t.Fatal(w.People[499])
	}
	if play.World.Time > 0 && !reflect.DeepEqual(play.World.People, w.People) {
		t.Fatal("headless divergence")
	}
	t.Log("matched", len(w.People), "at", w.Time)
}
func TestOperatingHall(t *testing.T) {
	s := market(t, "Works")
	w := s.Snapshot().World
	if len(w.People) != 500 || w.Market == nil || len(w.Market.Jobs) < 20 {
		t.Fatal("missing active plant")
	}
	command(t, s, "Closure", 1)
	w = command(t, s, "Advance", 2400)
	if w.People[499].Changes == 0 || w.People[499].Wages == 0 || w.People[499].Duty != "Waiting for aisle" {
		t.Fatal(w.People[499])
	}
	command(t, s, "Closure", 0)
	w = command(t, s, "Advance", 7200)
	if w.People[499].Duty == "Waiting for aisle" || w.Observation.Current.Shipped == 0 {
		t.Fatal("idle plant")
	}
}
func TestRenderedWorks(t *testing.T) {
	path := os.Getenv("WORKS_STATE")
	if path == "" {
		t.Skip("run npm run qualify")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v plant.View
	if err = json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	s := market(t, "Works")
	command(t, s, "Closure", 1)
	if instant, err := strconv.Atoi(os.Getenv("CLOSURE_END")); err == nil {
		command(t, s, "Advance", instant)
		command(t, s, "Closure", 0)
		for _, t1 := range []int{7200, 14400, 21600} {
			command(t, s, "Advance", t1)
		}
	}
	w := command(t, s, "Advance", v.World.Time)
	if !reflect.DeepEqual(w.People, v.World.People) || w.Cash != v.World.Cash || !reflect.DeepEqual(w.Market, v.World.Market) || !reflect.DeepEqual(w.Events, v.World.Events) {
		t.Fatal("renderer affected plant", w.Time, len(w.People), len(v.World.People), w.Cash, v.World.Cash)
	}
}
