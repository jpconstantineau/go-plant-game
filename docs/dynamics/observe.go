//go:build ignore

// go run docs/dynamics/observe.go | node docs/dynamics/render.mjs
// Read the game's public clock and views. Never open a player's save.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jpconstantineau/go-plant-game/plant"
)

type run struct {
	Name    string
	Buys    []string
	Samples [][]int
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func sample(v plant.View) []int {
	w := v.World
	m := w.Market
	var ports, blocked, queued, training, passing, pm int
	trust := 100
	for _, q := range v.Inquiries {
		trust = min(trust, q.Trust)
	}
	var walking, feeding, setup, moves, staged int
	for _, p := range w.People {
		training += p.Study
		if p.Walking {
			walking++
		}
	}
	onFeed := map[int]bool{}
	for i, v := range w.Site.Fleet {
		passing += v.PassingSeconds
		if v.Lot > 0 {
			p := w.People[6+i]
			if p.X/2 != v.At.X || p.Z/2 != v.At.Z || p.Walking || p.Role != v.Kind+" driver" {
				panic("invalid driver assignment")
			}
		}
		for _, id := range v.Feed.Lots {
			onFeed[id] = true
		}
	}
	occupied := map[int]bool{}
	var orders, received, late, pending, finished, dock, travel, shipped, running, waiting, down, faults, inputs, raw, semi, active int
	for _, o := range m.Orders {
		orders += o.Qty
		received += o.Received
		if o.Missed {
			late++
		}
	}
	for _, j := range m.Jobs {
		if j.Purchase != nil && j.Purchase.Finish*60 > w.Time {
			queued++
		}
		if j.Cancelled || j.Order == 0 {
			panic("unexpected stock or cancellation")
		}
		switch {
		case j.Depart > 0:
			shipped++
			if j.Arrival > w.Time/60 {
				travel++
			}
		case j.Loaded > 0:
			dock += j.Slots
			finished++
		case j.Ready > 0:
			finished++
		case !j.Released:
			pending++
		}
		for _, op := range j.Operations {
			moves += len(op.Moves)
			if op.End > 0 && op.Output == 0 {
				if op.Operator > 0 && !op.Suspended {
					p := w.People[op.Operator-1]
					if occupied[p.ID] || p.Walking || p.Role != op.Station || p.Duty == "Off shift" || p.Duty == "Break" {
						panic("operator unavailable or double booked")
					}
					occupied[p.ID] = true
				}

				active++
			}
		}
	}
	for _, l := range m.Lots {
		if strings.HasPrefix(l.Place, "Input · ") {
			staged += l.Qty
		}
		if len(l.Sources) == 0 && !onFeed[l.ID] {
			switch l.Place {
			case "Inbound", "Reserved", "Pallet", "Forklift":
				inputs += l.Qty
			case "Store":
				raw += l.Qty
			}
		} else if strings.HasPrefix(l.Place, "Output · ") && m.Jobs[l.Claim-1].Ready == 0 {
			semi += l.Qty
		}
	}
	for _, o := range v.Machines {
		feeding += o.Feeding
		setup += o.Changing
		if o.Tool == "Grinder" {
			running = o.Running
			waiting = o.Waiting
		}
	}
	for _, a := range w.Site.Layout {
		if a.OutputLot != 0 {
			ports++
		}
		blocked += a.BlockedSeconds
		pm += a.Services
		down += a.DownMinutes
		faults += a.Failures
	}
	var ledger int64
	for _, e := range w.Site.Ledger {
		ledger += e.Cents
	}
	if orders != pending+m.WIP()+finished+travel+received || received+travel != shipped || dock > w.Portfolio.Staging || m.WIP() > m.Limit || ledger != w.Cash || w.Site.Usage[0] > w.Site.Supply[0] {
		panic(fmt.Sprintf("unbalanced snapshot at %d s: orders %d, cash %d ledger %d", w.Time, orders, w.Cash, ledger))
	}
	return []int{orders, pending, m.WIP(), finished, dock, travel, received, late, running, waiting, down, faults, inputs, raw, semi, active, w.Site.Usage[0], len(w.People), int(w.Cash), shipped, walking, feeding, setup, moves, staged, ports, blocked, queued, trust, training, w.Portfolio.ReworkMinutes, passing, w.Site.ServiceWait, pm, w.Site.Transfer.Trips}
}

func measure(name string, buys ...string) run {
	dir, err := os.MkdirTemp("", "plant-observe-")
	check(err)
	defer os.RemoveAll(dir)
	s := plant.Library(dir)
	_, err = s.Create("Observation", "Workshop")
	check(err)
	defer s.Close()
	for _, tool := range buys {
		w := s.Snapshot().World
		_, err = s.Apply(plant.Action{ID: w.ID, Revision: w.Revision, Kind: "Build", Tool: tool})
		check(err)
	}
	r := run{Name: name, Buys: buys}
	start := time.Unix(10, 0)
	plant.Tick(s, start)
	for minute := 0; minute <= 480; minute++ {
		if minute > 0 {
			plant.Tick(s, start.Add(time.Second*time.Duration(minute)))
		}
		v := s.Snapshot()
		if v.World.Time != minute*60 || v.SaveError != "" {
			panic("clock or autosave failure")
		}
		r.Samples = append(r.Samples, sample(v))
	}
	fmt.Fprintln(os.Stderr, name, r.Samples[480])
	return r
}

func main() {
	catalog := plant.Library("").Catalog()
	runs := []run{
		measure("One grinder", "Saw", "Saw", "Grinder"),
		measure("Two grinders", "Saw", "Saw", "Grinder", "Grinder"),
		measure("Two grinders + rack", "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack"),
		measure("Two grinders + rack + bay", "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay"),
		measure("Two + rack + bay + auto", "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay", "Assembly"),
		measure("One grinder + rack", "Saw", "Saw", "Grinder", "Dispatch rack"),
		measure("One grinder + bay", "Saw", "Saw", "Grinder", "Maintenance bay"),
		measure("Two grinders + bay", "Saw", "Saw", "Grinder", "Grinder", "Maintenance bay"),
		measure("One grinder + rack + bay", "Saw", "Saw", "Grinder", "Dispatch rack", "Maintenance bay"),
		measure("Two + rack + bay + belt", "Saw", "Saw", "Grinder", "Grinder", "Dispatch rack", "Maintenance bay", "Transfer belt"),
	}
	check(json.NewEncoder(os.Stdout).Encode(map[string]any{"catalog": catalog, "runs": runs}))
}
