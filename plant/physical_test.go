package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"reflect"
	"slices"
	"testing"
)

func physicalShop(t *testing.T, tools ...string) *plant.Session {
	t.Helper()
	s := market(t, "Workshop")
	command(t, s, "Speed", 0)
	for _, tool := range tools {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}
func TestWorkshopCarriesEveryInput(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	w := command(t, s, "Advance", 5400)
	j := w.Market.Jobs[0]
	if j.Recipe.Code != "pump" || j.Depart == 0 {
		t.Fatal("pump did not ship", j)
	}
	for i, op := range j.Operations {
		for _, id := range op.Inputs {
			lot := w.Market.Lots[id-1]
			if !slices.ContainsFunc(op.Moves, func(m plant.FeedMove) bool {
				return slices.Contains(m.Lots, id) && m.To == op.Station && m.Driver > 0 && w.People[m.Driver-1].Role == m.Vehicle+" driver" && m.Loaded >= m.Booked+10 && m.Delivered >= m.Loaded+10 && m.Delivered == lot.Arrive
			}) {
				t.Fatalf("lot %d has no qualified carrier to %s", id, op.Station)
			}
			if lot.Arrive <= 0 || lot.Arrive > op.Start*60 {
				t.Fatalf("%s reached %s at %d before start %d without transport", lot.Item, op.Station, lot.Arrive, op.Start*60)
			}
			for _, prev := range j.Operations[:i] {
				if prev.Output == id && lot.Arrive <= prev.End*60+20 {
					t.Fatalf("instant handoff from %s to %s", prev.Station, op.Station)
				}
			}
		}
	}
}

func TestShopSkillRouting(t *testing.T) {
	s := physicalShop(t)
	command(t, s, "Advance", 3000)
	for _, tool := range []string{"Assembly", "Grinder"} {
		if err := send(s, plant.Action{Kind: "Build", Tool: tool}); err != nil {
			t.Fatal(err)
		}
	}
	w := command(t, s, "Advance", 4200)
	if w.People[10].Role != "Workshop relief" || len(w.People) != 13 || w.People[12].Role != "Grinder" {
		t.Fatal("assigned a bench worker to precision grinding", w.People[10:])
	}
}
func TestShopWalkToVehicles(t *testing.T) {
	s := physicalShop(t)
	for second := 175; second < 210; second++ {
		w := command(t, s, "Advance", second)
		for _, p := range w.People {
			if p.Worked < 2 && (p.X != 1 || p.Z != 9) {
				t.Fatal("new hire teleported to post", p)
			}
		}
	}
}
func TestShopFixtures(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	w := command(t, s, "Advance", 5400)
	j := w.Market.Jobs[1]
	if j.Operations[0].Setup != 0 || j.Operations[1].Setup != 3 {
		t.Fatal("same stock cut, new ground profile", j.Operations)
	}
}

func TestWorkshopExclusiveDuties(t *testing.T) {
	s := physicalShop(t, "Mill", "Wiring", "Calibration", "Wiring", "Dispatch rack", "Maintenance bay")
	supervised, held, change := 0, 0, 0
	for minute := 1; minute <= 480; minute++ {
		w := command(t, s, "Advance", minute*60)
		occupied := map[int]string{}
		claim := func(id int, where string, port plant.Point) {
			if id == 0 || id > len(w.People) {
				t.Fatal("missing operator", where)
			}
			p := w.People[id-1]
			if p.Walking || p.X/2 != port.X || p.Z/2 != port.Z || p.Duty == "Break" || p.Duty == "Off shift" || occupied[id] != "" {
				t.Fatalf("min %d: %s assigned %s and %s at %v while %v", minute, p.Name, where, occupied[id], port, p)
			}
			occupied[id] = where
		}
		for _, j := range w.Market.Jobs {
			for i, o := range j.Operations {
				if o.End == 0 || o.Output != 0 {
					continue
				}
				if o.Suspended {
					held++
					continue
				}
				if o.SetupLeft > 0 {
					change++
				}
				found := false
				for _, a := range w.Site.Layout {
					key := a.Unit
					if key == "" {
						key = a.Kind
					}
					if key != o.Station {
						continue
					}
					found = true
					claim(o.Operator, key, a.Port)
					if w.People[o.Operator-1].Role != key {
						t.Fatal("operator left station")
					}
					if tool := j.Recipe.Steps[i].Tool; tool == "Wiring" || tool == "Calibration" {
						claim(3, "supervision", a.Port)
						supervised++
					}
				}
				if !found {
					t.Fatal(o.Station)
				}
			}
		}
	}
	if supervised == 0 || held == 0 || change == 0 {
		t.Fatal("did not exercise supervision, interruptions and setup", supervised, held, change)
	}
}
func TestWorkshopInFlightReplay(t *testing.T) {
	s := physicalShop(t, "Saw", "Grinder")
	for sec := 600; sec <= 1800; sec += 5 {
		w := command(t, s, "Advance", sec)
		for _, v := range w.Site.Fleet {
			if v.Feed.From != "Saw" || v.Stage != "Travel" {
				continue
			}
			if err := send(s, plant.Action{Kind: "Demolish", Tool: v.Feed.To}); err != nil {
				t.Fatal(err)
			}
			id, err := s.Export()
			if err != nil {
				t.Fatal(err)
			}
			finish := func() plant.World { command(t, s, "Advance", 7200); return command(t, s, "Advance", 10800) }
			a := finish()
			s.Close()
			if _, err = s.Open(id); err != nil {
				t.Fatal(err)
			}
			b := finish()
			if a.Cash != b.Cash || !reflect.DeepEqual(a.Market, b.Market) || !reflect.DeepEqual(a.Site.Fleet, b.Site.Fleet) || a.Market.Orders[0].Received == 0 {
				t.Fatal("lost load or divergence on reopen")
			}
			return
		}
	}
	t.Fatal("no transfer between cells observed")
}
