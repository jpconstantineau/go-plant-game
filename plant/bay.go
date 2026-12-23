package plant

import (
	"errors"
	"maps"
	"slices"
)

// Preview the very same build on an isolated plan. Never reserve a serial,
// commit money or move the installer while the pointer is moving.
type BuildPreview struct {
	Assets []Asset
	Cost   int64
}

func (s *Session) PreviewBuild(a Action) (BuildPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := &s.view.World
	if s.db == nil || a.ID != w.ID || w.Mode != "Workshop" || a.Value != w.Focus {
		return BuildPreview{}, errors.New("choose the current workshop")
	}
	h := *w.hall(w.Focus)
	p := *h.Portfolio
	p.Serial = maps.Clone(p.Serial)
	h.Portfolio = &p
	h.Site = h.Site.clone()
	before, quote := len(h.Site.Layout), h.Site.Quote
	if err := h.buildWorkshop(a); err != nil {
		return BuildPreview{}, err
	}
	return BuildPreview{Assets: h.Site.Layout[before:], Cost: h.Site.Quote - quote}, nil
}

func (a Asset) pad() Point { return a.Point.plus(directions[(a.PadFace+2)%4]) }

// Aisle Turn is reserved for one-way routing. A pad's facing is independent.
// Construct from the nearest existing network edge, even for a backwards drag.
func (s *Site) addRun(a Action) error {
	bay := a.Tool == "Production bay"
	n := a.Length
	if n == 0 {
		n = 1
		if bay {
			n = 4
		}
	}
	if n < 1 || n > 60 {
		return errors.New("choose a length of 1 to 60 squares")
	}
	if !bay && a.Widen {
		pt := Point{a.X, a.Z}
		for range n {
			if !s.narrow(pt) || slices.ContainsFunc(s.Layout, func(b Asset) bool { return b.Point == pt && b.Widen }) {
				return errors.New("widen a run of live single-track squares")
			}
			// A temporary striping job keeps the old lane open until commissioning.
			s.Layout = append(s.Layout, Asset{Kind: "Services", Unit: "Passing lane", Point: pt, Port: pt, Width: 1, Depth: 1, State: "Draft", Widen: true, Cost: 1000})
			s.Quote += 1000
			pt = pt.plus(directions[a.Turn])
		}
		return nil
	}
	blocked, aisles := map[Point]bool{}, map[Point]bool{}
	for _, b := range s.Layout {
		switch b.Kind {
		case "Aisle":
			aisles[b.Point] = true
			if b.Bay {
				blocked[b.pad()] = true
			}
		case "Services":
		default:
			for x := b.X; x < b.X+b.Width; x++ {
				for z := b.Z; z < b.Z+b.Depth; z++ {
					blocked[Point{x, z}] = true
				}
			}
		}
	}
	valid := func(p Point) bool { return p.inside() && p.Z >= 3 && p.X < s.width() && !blocked[p] }
	origin := Point{a.X, a.Z}
	d := directions[a.Turn]
	step := d
	if bay {
		step = Point{1, 0}
		if d.X != 0 {
			step = Point{0, 1}
		}
	}
	ports := make([]Point, 0, n)
	for range n {
		p := origin
		if bay {
			if !valid(p) || aisles[p] {
				return errors.New("pad overlaps reserved or occupied space")
			}
			blocked[p] = true
			p = p.plus(d)
		}
		if !valid(p) || aisles[p] {
			return errors.New("choose clear aisle squares inside the hall")
		}
		ports = append(ports, p)
		origin = origin.plus(step)
	}
	if s.Greenfield && len(aisles) == 0 {
		if !slices.Contains(ports, gate) {
			return errors.New("first aisle must cover the west entrance (0,4)")
		}
		aisles[Point{-1, 4}] = true
	}
	queue := slices.Clone(ports)
	back := map[Point]Point{}
	for _, port := range ports {
		back[port] = port
	}
	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]
		if aisles[pos] {
			var path []Point
			for pos = back[pos]; ; pos = back[pos] {
				path = append(path, pos)
				if back[pos] == pos {
					break
				}
			}
			pivot := slices.Index(ports, pos)
			for i := pivot - 1; i >= 0; i-- {
				path = append(path, ports[i])
			}
			path = append(path, ports[pivot+1:]...)
			for _, pt := range path {
				if err := s.place("Aisle", pt, 0); err != nil {
					return err
				}
				if !bay && a.Narrow {
					b := &s.Layout[len(s.Layout)-1]
					b.Narrow = true
					b.Cost -= 1000
					s.Quote -= 1000
				}
				if bay && slices.Contains(ports, pt) {
					b := &s.Layout[len(s.Layout)-1]
					b.Bay = true
					b.PadFace = a.Turn
				}
				if err := s.place("Services", pt, 0); err != nil {
					return err
				}
			}
			return nil
		}
		for _, dir := range directions {
			next := pos.plus(dir)
			if _, seen := back[next]; seen || !valid(next) && !aisles[next] || (!bay || a.Manual) && !aisles[next] {
				continue
			}
			back[next] = pos
			queue = append(queue, next)
		}
	}
	return errors.New("connect this run to an aisle or enable automatic bay links")
}

func (s *Site) fit(a Action, cost int64) error {
	width, depth := 1, 1
	if slices.Contains(equipment[:], a.Tool) {
		if a.Turn%2 == 0 {
			width = 2
		} else {
			depth = 2
		}
	}
	for _, cell := range s.Layout {
		if cell.Kind != "Aisle" {
			continue
		}
		point := cell.Point.plus(directions[(a.Turn+2)%4])
		if (a.X != 0 || a.Z != 0) && point != (Point{a.X, a.Z}) {
			continue
		}
		if !point.inside() || point.Z < 3 || point.X+width > s.width() || point.Z+depth > 40 {
			continue
		}
		unit := Asset{Kind: a.Tool, Point: point, State: "Draft", Port: cell.Point, Width: width, Depth: depth, Turn: a.Turn, Cost: cost}
		if a.Tool == "Truck dock" && point.X != 0 {
			continue
		}
		if a.Tool == "Cart" || a.Tool == "Forklift" {
			if slices.ContainsFunc(s.Layout, func(b Asset) bool { return (b.Kind == "Cart" || b.Kind == "Forklift") && b.Port == cell.Point }) {
				continue
			}
		}
		if slices.ContainsFunc(s.Layout, func(b Asset) bool {
			if b.Bay && unit.contains(b.pad()) && b.PadFace != a.Turn {
				return true
			}
			return b.Kind != "Services" && b.X < point.X+width && point.X < b.X+b.Width && b.Z < point.Z+depth && point.Z < b.Z+b.Depth
		}) {
			continue
		}
		if len(s.path("Services", gate, cell.Point, false)) == 0 || len(s.path("Aisle", gate, cell.Point, false)) == 0 {
			continue
		}
		s.Layout = append(s.Layout, unit)
		s.Quote += cost
		return nil
	}
	return errors.New("face a powered aisle and leave the full footprint clear")
}
