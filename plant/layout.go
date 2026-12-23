package plant

import (
	"errors"
	"fmt"
	"slices"
)

type Point struct{ X, Z int }

var directions = []Point{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}
var gate = Point{0, 4}

func (p Point) plus(q Point) Point { return Point{p.X + q.X, p.Z + q.Z} }
func (p Point) inside() bool       { return p.X >= 0 && p.Z >= 0 && p.X < 76 && p.Z < 40 }

type Asset struct {
	Narrow, Widen                                                bool   `json:",omitempty"`
	RunMinutes, ChangeMinutes, HoldMinutes, Monitored, Completed int    `json:",omitempty"`
	SpillLot, SpillQty                                           int    `json:",omitempty"`
	ManualBench                                                  bool   `json:",omitempty"`
	PadFace                                                      int    `json:",omitempty"`
	Bay                                                          bool   `json:",omitempty"`
	PartIssued, Preventive                                       bool   `json:",omitempty"`
	Services                                                     int    `json:",omitempty"`
	OutputLot, BlockedSeconds                                    int    `json:",omitempty"`
	Unit                                                         string `json:",omitempty"`
	Wear, ServiceAt, RepairLeft, Failures, DownMinutes           int
	Kind, State                                                  string
	Point
	Port               Point
	Width, Depth, Turn int
	Cost               int64
}

var prices = map[string]int64{"Annex store": 200, "Feeder": 300, "Aisle": 20, "Services": 30, "Saw": 600, "Grinder": 1200, "Assembly": 800, "Test": 600, "Receiving": 400, "Shipping": 400, "Raw": 200, "Finished": 200, "WIP": 200, "Hold": 200, "Cart": 200, "Forklift": 400}

func (a Asset) contains(p Point) bool {
	return p.X >= a.X && p.Z >= a.Z && p.X < a.X+a.Width && p.Z < a.Z+a.Depth
}
func (a Asset) zone() bool { return a.Kind != "Aisle" && a.Kind != "Services" }
func (s *Site) place(kind string, p Point, turn int) error {
	if prices[kind] == 0 || turn < 0 || turn > 3 || !p.inside() {
		return errors.New("invalid site or item")
	}
	a := Asset{Kind: kind, State: "Draft", Point: p, Width: 1, Depth: 1, Cost: prices[kind] * 100, Port: p, Turn: turn}
	if a.zone() {
		a.Port = p.plus(directions[turn])
	}
	if slices.Contains(equipment[:], kind) {
		if turn%2 == 0 {
			a.Width = 2
		} else {
			a.Depth = 2
		}
	}
	if !a.Port.inside() || a.X+a.Width > s.width() || a.Port.X >= s.width() || a.Z+a.Depth > 40 || a.zone() && a.contains(gate) {
		return errors.New("leave the entrance and a service cell clear")
	}
	for _, b := range s.Layout {
		if (a.Kind == "Services") != (b.Kind == "Services") {
			continue
		}
		if a.X < b.X+b.Width && b.X < a.X+a.Width && a.Z < b.Z+b.Depth && b.Z < a.Z+a.Depth {
			return errors.New("footprint occupied")
		}
		if a.zone() && b.zone() && (b.contains(a.Port) || a.contains(b.Port)) {
			return errors.New("service access blocked")
		}
	}
	s.Layout = append(s.Layout, a)
	s.Quote += a.Cost
	return nil
}
func (s *Site) template() error {
	if len(s.Layout) > 0 {
		return errors.New("clear draft before using a template")
	}
	for x := 0; x < 16; x++ {
		for _, k := range []string{"Aisle", "Services"} {
			if err := s.place(k, Point{x, 4}, 0); err != nil {
				return err
			}
		}
	}
	for i, k := range equipment {
		if err := s.place(k, Point{4 + i*3, 3}, 0); err != nil {
			return err
		}
	}
	for i, k := range []string{"Receiving", "Raw", "Cart", "WIP", "Forklift", "Hold", "Finished", "Shipping"} {
		if err := s.place(k, Point{[]int{0, 2, 3, 6, 8, 10, 13, 15}[i], 5}, 2); err != nil {
			return err
		}
	}
	return nil
}

// Walk the connected grid in a fixed order to give equal-length paths a stable tie break.
func (s *Site) path(kind string, start, end Point, live bool) []Point {
	oneWay := map[Point]int{}
	cells := map[Point]bool{}
	for _, a := range s.Layout {
		if a.State != "Drained" && a.Kind == kind && (!live || a.State == "Live") {
			cells[a.Point] = true
			if kind == "Aisle" {
				oneWay[a.Point] = a.Turn
			}
		}
	}
	if !cells[start] || !cells[end] {
		return nil
	}
	queue := []Point{start}
	prev := map[Point]Point{start: start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == end {
			path := []Point{p}
			for p != start {
				p = prev[p]
				path = append(path, p)
			}
			slices.Reverse(path)
			return path
		}
		for index, d := range directions {
			if turn := oneWay[p]; turn != 0 && turn != index {
				continue
			}
			q := p.plus(d)
			if _, ok := prev[q]; !ok && cells[q] {
				prev[q] = p
				queue = append(queue, q)
			}
		}
	}
	return nil
}
func (s *Site) inspect() string {
	for _, a := range s.Layout {
		if a.Kind != "Services" && a.State != "Drained" && len(s.path("Aisle", gate, a.Port, false)) == 0 {
			return fmt.Sprintf("%s needs a connected aisle to %d,%d", a.Kind, a.Port.X, a.Port.Z)
		}
	}
	return ""
}
func (s *Site) edit(a Action) error {
	if s.Relocation != nil && a.Kind != "Approve" {
		return errors.New("cancel or approve the move first")
	}
	if a.Kind == "Cancel" && s.Reserved == 0 {
		s.Approved = false
		return nil
	}
	if s.Approved {
		return errors.New("installation already approved")
	}
	var err error
	switch a.Kind {
	case "Template":
		err = s.template()
	case "Place":
		err = s.place(a.Tool, Point{a.X, a.Z}, a.Value)
	case "Undo", "Clear":
		if s.BypassPlan {
			s.Layout = s.Layout[:s.Original]
			s.Quote = 0
			s.BypassPlan = false
			s.Progress = ""
			return nil
		}
		if s.Expanding {
			s.Layout = s.Layout[:s.Original]
			s.Quote = 0
			s.Expanding = false
			s.Progress = ""
			return nil
		}
		if s.Belt.Planned {
			s.Quote -= 35000
			s.Belt = Conveyor{}
			if a.Kind == "Undo" {
				return nil
			}
		}
		for len(s.Layout) > 0 && s.Layout[len(s.Layout)-1].State == "Draft" {
			s.Quote -= s.Layout[len(s.Layout)-1].Cost
			s.Layout = s.Layout[:len(s.Layout)-1]
			if a.Kind == "Undo" {
				break
			}
		}
	case "Approve":
		if s.Quote == 0 {
			return errors.New("empty plan")
		}
		if msg := s.inspect(); msg != "" {
			return errors.New(msg)
		}
		s.Approved = true
	default:
		return errors.New("unknown planning action")
	}
	s.Warning = s.inspect()
	return err
}
func (s *Site) width() int {
	if s.Extended || s.Expanding {
		return 76
	}
	return 60
}
func (s *Site) expand() error {
	if s.Extended || s.Expanding || s.Quote != 0 || s.asset("Shipping") == nil {
		return errors.New("requires commissioned core and free east boundary")
	}
	draft := s.clone()
	draft.Expanding = true
	draft.Original = len(s.Layout)
	for x := 16; x <= 61; x++ {
		for _, kind := range []string{"Aisle", "Services"} {
			if err := draft.place(kind, Point{x, 4}, 0); err != nil {
				return err
			}
		}
	}
	if err := draft.place("Feeder", Point{60, 3}, 0); err != nil {
		return err
	}
	if err := draft.place("Annex store", Point{61, 5}, 2); err != nil {
		return err
	}
	draft.Quote += 50000
	draft.Progress = "Land $500 · links $2300 · shared +40 kW and 48 raw slots · crossing 7,4"
	*s = *draft
	return nil
}
func (s *Site) bypass() error {
	if s.Bypassed || s.Quote > 0 || s.asset("Shipping") == nil {
		return errors.New("requires an unobstructed live receiving aisle")
	}
	draft := s.clone()
	draft.BypassPlan = true
	draft.Original = len(s.Layout)
	for x := 0; x <= 2; x++ {
		if err := draft.place("Aisle", Point{x, 3}, 0); err != nil {
			return err
		}
	}
	draft.Progress = "Divert around 1,4 after existing trips clear"
	*s = *draft
	return nil
}
func (s *Site) drain() {
	p := Point{1, 4}
	for _, v := range s.Fleet {
		if v.At == p || slices.Contains(v.Path, p) {
			s.Progress = "Draining link"
			return
		}
	}
	for i, a := range s.Layout {
		if a.Point == p && a.Kind == "Aisle" {
			s.Layout[i].State = "Drained"
			s.Bypassed = true
			s.BypassPlan = false
			s.Progress = "Bypass open"
			return
		}
	}
}
