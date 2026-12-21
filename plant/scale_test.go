package plant_test

import (
	"encoding/json"
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"reflect"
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
