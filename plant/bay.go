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

// A bay has four work pads and a parallel service aisle. Route the spur
// around equipment and reserved pads, starting construction at the live end.
func (s *Site) addBay(origin Point) error {
	if origin.Z < 3 || origin.Z >= 39 || origin.X < 0 || origin.X > s.width()-4 {
		return errors.New("choose four open columns inside the hall, clear of the office")
	}
	blocked := map[Point]bool{}
	aisles := map[Point]bool{}
	for _, a := range s.Layout {
		switch a.Kind {
		case "Aisle":
			aisles[a.Point] = true
			if a.Bay {
				blocked[Point{a.X, a.Z - 1}] = true
			}
		case "Services":
		default:
			for x := a.X; x < a.X+a.Width; x++ {
				for z := a.Z; z < a.Z+a.Depth; z++ {
					blocked[Point{x, z}] = true
				}
			}
		}
	}
	var ports []Point
	for x := origin.X; x < origin.X+4; x++ {
		pad, port := Point{x, origin.Z}, Point{x, origin.Z + 1}
		if blocked[pad] || blocked[port] || aisles[pad] || aisles[port] {
			return errors.New("bay needs a clear four by two rectangle")
		}
		blocked[pad] = true
		ports = append(ports, port)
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
			// Build toward the connected pad, then extend in both directions.
			var path []Point
			for pos = back[pos]; ; pos = back[pos] {
				path = append(path, pos)
				if back[pos] == pos {
					break
				}
			}
			for x := pos.X - 1; x >= origin.X; x-- {
				path = append(path, Point{x, pos.Z})
			}
			for x := pos.X + 1; x < origin.X+4; x++ {
				path = append(path, Point{x, pos.Z})
			}
			for _, pt := range path {
				if err := s.place("Aisle", pt, 0); err != nil {
					return err
				}
				s.Layout[len(s.Layout)-1].Bay = slices.Contains(ports, pt)
				if err := s.place("Services", pt, 0); err != nil {
					return err
				}
			}
			return nil
		}
		for _, d := range directions {
			next := pos.plus(d)
			if _, seen := back[next]; seen || blocked[next] || next.Z < 3 || next.X >= s.width() || !next.inside() {
				continue
			}
			back[next] = pos
			queue = append(queue, next)
		}
	}
	return errors.New("no route for power and material handling")
}
