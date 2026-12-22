// Command showcase builds an ordinary, playable district through the public session.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"

	"github.com/jpconstantineau/go-plant-game/plant"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	dir := os.Getenv("PLANT_SAVES")
	if dir == "" {
		home, err := os.UserConfigDir()
		check(err)
		dir = filepath.Join(home, "PlantFloor", "Saves")
	}
	s := plant.Library(dir)
	v, err := s.Create("Atlas Works · 120 halls", "Campus")
	check(err)
	apply := func(a plant.Action) {
		a.ID = v.World.ID
		a.Revision = v.World.Revision
		v, err = s.Apply(a)
		if err != nil {
			log.Fatalf("%+v: %v", a, err)
		}
	}
	apply(plant.Action{Kind: "Speed"})
	for _, a := range []plant.Action{
		{Tool: "Aisle", X: 7, Z: 5, Length: 3},
		{Tool: "Production bay", X: 8, Z: 8, Length: 6, Turn: 1, Manual: true},
		{Tool: "Parts rack", X: 8, Z: 8, Turn: 1},
		{Tool: "Goods rack", X: 8, Z: 9, Turn: 1},
		{Tool: "Tank crimper", X: 8, Z: 10, Turn: 1},
		{Tool: "Leak test", X: 8, Z: 11, Turn: 1},
		{Tool: "Assembly", X: 8, Z: 12, Turn: 1},
		{Tool: "Production bay", X: 2, Z: 9, Length: 5, Turn: 2},
		{Tool: "Fabric cutter", X: 2, Z: 9, Turn: 2},
		{Tool: "Upholstery", X: 3, Z: 9, Turn: 2},
		{Tool: "Dispatch rack", X: 4, Z: 9, Turn: 2},
		{Tool: "Transfer belt", X: 5, Z: 9, Turn: 2},
		{Tool: "Maintenance bay", X: 6, Z: 9, Turn: 2},
	} {
		a.Kind = "Build"
		apply(a)
	}
	for _, minute := range []int{120, 235, 275, 285, 295, 305, 315, 325, 335, 345, 355, 365, 375, 385, 395, 405, 415, 425, 435, 445, 455, 465, 475} {
		apply(plant.Action{Kind: "Advance", Value: minute * 60})
		active, paired, workers, shipped, focus, best := 0, 0, 0, 0, 0, 0
		products := map[string]bool{}
		for _, h := range v.Campus {
			score := 0
			workers += h.OnDuty
			shipped += h.Shipped
			for _, l := range h.Lines {
				if l.Setup > 0 {
					continue
				}
				products[l.Product] = true
				active++
				score++
				if l.Units > 1 {
					paired++
					score += 2
				}
			}
			if score > best {
				focus = h.Number
				best = score
			}
		}
		fmt.Printf("minute %d, %d on duty, %d shipped, %d processing (%d paired), %d products, best H%d\n", minute, workers, shipped, active, paired, len(products), focus+1)
		if minute < 275 || active < 65 || paired < 3 || len(products) < 20 {
			continue
		}
		apply(plant.Action{Kind: "ViewHall", Value: focus})
		id := v.World.ID
		check(s.Save())
		check(s.Close())
		restored, err := s.Open(id)
		check(err)
		if restored.Speed != 0 || !reflect.DeepEqual(v.Campus, restored.Campus) || !reflect.DeepEqual(v.World.Market, restored.World.Market) {
			log.Fatal("showcase checkpoint mismatch")
		}
		check(s.Close())
		fmt.Println(filepath.Join(dir, id+".sqlite"))
		return
	}
	log.Fatal("no suitable district snapshot")
}
