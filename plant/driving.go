package plant

import (
	"fmt"
	"math"
	"slices"
)

func (w *World) stopBefore(end int) bool {
	// Local shift boundaries include the B crew and each scheduled break.
	start := w.Time % 86400
	for _, cut := range []int{14400, 28800, 43200, 57600, 86400} {
		if start < cut && start+end-w.Time >= cut {
			return true
		}
	}
	return false
}
func (w *World) mobile(v *Vehicle) bool {
	return w.Mode == "Workshop" && (v.Kind == "Cart" || v.Kind == "Forklift")
}

func delta(p, q Point) Point        { return Point{q.X - p.X, q.Z - p.Z} }
func perpendicular(a, b Point) bool { return a.X*b.Z != 0 || a.Z*b.X != 0 }
func (s *Site) narrow(p Point) bool {
	for i := range s.Layout {
		a := &s.Layout[i]
		if a.Kind == "Aisle" && a.Point == p && a.State == "Live" {
			return a.Narrow
		}
	}
	return false
}
func (v *Vehicle) claims(p Point) bool {
	if v.Yielded && v.At == p {
		return true
	}
	for _, m := range v.Motion {
		if m.From == p || m.To == p || m.Out != (Point{}) && m.To.plus(m.Out) == p {
			return true
		}
	}
	return false
}

func bend(from, to Point, rest []Point) Point {
	if len(rest) > 0 {
		d := delta(to, rest[0])
		if perpendicular(delta(from, to), d) {
			return d
		}
	}
	return Point{}
}

// Cross the entire body diagonal plus clearance through a right angle.
// Dimensions are hundredths of a schematic metre in the compact floor
// model. A single-lane bend has 76 units, a two-lane apron has 115.
// Forks and the pallet extend beyond the empty carriage.
func (s *Site) fitsTurn(p Point, kind string, loaded bool) bool {
	span := 115
	if s.narrow(p) {
		span = 76
	}
	length, width := 50, 46
	if kind == "Forklift" && loaded {
		length = 64
	}
	clear := span - 6
	return length*length+width*width <= clear*clear
}

// Shortest path on tiles alone can choose an unusable turn. Search by
// incoming direction as well, preserving any mandatory via point.
func (s *Site) loadedPath(v *Vehicle, from, to Point) []Point {
	path := s.path("Aisle", from, to, true)
	if v.Kind != "Forklift" {
		return path
	}
	for i := 1; i+1 < len(path); i++ {
		if bend(path[i-1], path[i], path[i+1:]) == (Point{}) || s.fitsTurn(path[i], v.Kind, true) {
			continue
		}
		type step struct{ at, dir Point }
		start := step{at: from}
		seen := map[step]step{start: start}
		queue := []step{start}
		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]
			if node.at == to {
				var detour []Point
				for ; node != start; node = seen[node] {
					detour = append(detour, node.at)
				}
				detour = append(detour, from)
				slices.Reverse(detour)
				return detour
			}
			for _, d := range directions {
				q := step{node.at.plus(d), d}
				if _, ok := seen[q]; ok || q.at == from || !s.link(node.at, q.at) {
					continue
				}
				if perpendicular(node.dir, d) && !s.fitsTurn(node.at, v.Kind, true) {
					continue
				}
				if d == (Point{-node.dir.X, -node.dir.Z}) {
					continue
				}
				seen[q] = node
				queue = append(queue, q)
			}
		}
		// No bypass. Stop before the problem and show the builder where to widen.
		break
	}
	return path
}

// Bound the rotating chassis and overhanging pallet in the two road
// axes. Sample both half-arcs with padding larger than the displacement
// between samples. Straight approaches use the parallel strips.
func turnBeside(v, other *Vehicle, in, out Point) bool {
	if other.Yielded || len(other.Motion) > 0 || other.Bend != (Point{}) {
		return false
	}
	// Same lane will be resolved by clearLane, then checked again.
	if v.Lane == other.Lane {
		return true
	}
	sep := .55 * float64(other.Lane-v.Lane)
	parked := .25
	if other.Kind == "Forklift" && (other.Stage == "Travel" || other.Stage == "Unload") {
		parked = .37
	}
	reach := .25
	if v.Kind == "Forklift" && v.Stage == "Travel" {
		reach = .37
	}
	if parked+.23 >= .55 {
		return false
	}
	for i := 0; i <= 128; i++ {
		t := float64(i) / 128
		u := 1 - t
		x, z := .32*(t*t*float64(out.X)-u*u*float64(in.X)), .32*(t*t*float64(out.Z)-u*u*float64(in.Z))
		norm := math.Hypot(u, t)
		dx, dz := math.Abs(u*float64(in.X)+t*float64(out.X))/norm, math.Abs(u*float64(in.Z)+t*float64(out.Z))/norm
		if math.Abs(sep-x) < parked+reach*dx+.23*dz+.014 && math.Abs(sep-z) < parked+reach*dz+.23*dx+.014 {
			return false
		}
	}
	return true
}

// A marked two-track corner has a turning apron. A single-track corner
// cannot take the swept load. Waiting retains the lot and allows widening
// without removing the original route under the driver.
func (w *World) obstruction(v *Vehicle, from, to Point, rest []Point) string {
	s := w.Site
	out := bend(from, to, rest)
	turning := out != (Point{})
	narrow := s.narrow(to)
	if turning && !s.fitsTurn(to, v.Kind, v.Stage == "Travel") {
		return "Load needs a wider turn · widen corner " + fmt.Sprintf("(%d,%d)", to.X, to.Z)
	}
	for i := range s.Fleet {
		other := &s.Fleet[i]
		if v == other {
			continue
		}
		if (other.claims(from) || other.claims(to)) && !s.parallel(v, other, from, to, turning) {
			return "Yield to moving " + other.Kind
		}
		if narrow && other.At == to {
			return "Single track · " + other.Kind
		}
		if turning {
			exit := to.plus(out)
			if other.claims(exit) || other.At == to && !turnBeside(v, other, delta(from, to), out) || other.At == exit && s.narrow(exit) {
				return "Turn occupied · " + other.Kind
			}
		}
		// Don't admit opposing loads into the same single-track run.
		if narrow {
			for _, p := range rest {
				if !s.narrow(p) {
					break
				}
				if other.At == p || other.claims(p) {
					return "Single track · " + other.Kind
				}
			}
		}
	}
	if turning {
		exit := to.plus(out)
		if !s.link(to, exit) {
			return "Turn exit disconnected"
		}
		for i := range w.People {
			p := &w.People[i]
			if p.Walking && (p.WalkTo == exit || (Point{p.X / 2, p.Z / 2}) == exit) {
				return "Yield at turn"
			}
		}
		if w.Factory != nil {
			_, e := w.Factory.locks(exit.Z)
			if e[exit.X] > w.Time {
				return "Turn exit occupied"
			}
		}
	}
	return ""
}

// Two marked lanes can carry opposed traffic together on straight links.
func (s *Site) parallel(v, other *Vehicle, from, to Point, turning bool) bool {
	if turning || v.Bend != (Point{}) || v.Yielded || other.Yielded || v.Lane == other.Lane || s.narrow(from) || s.narrow(to) {
		return false
	}
	for _, m := range other.Motion {
		if m.In != (Point{}) || m.Out != (Point{}) || perpendicular(delta(from, to), delta(m.From, m.To)) {
			return false
		}
	}
	return true
}

// Look ahead only along a clear straight. A crossing, junction manoeuvre,
// pedestrian, stopped truck or spill ends the reservation before the hazard.
// All reserved endpoints stay closed to new traffic through braking.
func (w *World) runway(v *Vehicle) int {
	s := w.Site
	n := 1
	dir := delta(v.At, v.Path[0])
	cross := Point{7, 4}
	if v.SlowPass || v.Entering || v.Bend != (Point{}) {
		return n
	}
	corner := bend(v.At, v.Path[0], v.Path[1:]) != (Point{})
	for ; n < min(4, len(v.Path)); n++ {
		a, b := v.Path[n-1], v.Path[n]
		if (!corner && delta(a, b) != dir) || (corner && n > 1) || b == cross || bend(a, b, v.Path[n+1:]) != (Point{}) || !s.link(a, b) || w.obstruction(v, a, b, v.Path[n+1:]) != "" {
			break
		}
		if f := w.Factory; f != nil {
			_, e := f.locks(b.Z)
			if e[b.X] > w.Time {
				break
			}
		}
		for i := range s.Fleet {
			if s.Fleet[i].At == b {
				return n
			}
		}
		for i := range w.People {
			p := &w.People[i]
			if p.Walking && (p.WalkTo == b || (Point{p.X / 2, p.Z / 2}) == b) {
				return n
			}
		}
		for i := range s.Layout {
			x := &s.Layout[i]
			if x.SpillQty > 0 && (x.Port == a || x.Port == b) {
				return n
			}
		}
	}
	return n
}

// Each edge is 2 m. At cruise an empty vehicle covers it in two
// seconds. A pallet takes three. A two-second linear speed ramp costs
// one extra second relative to cruise at each end of the reservation.
func (w *World) depart(v *Vehicle) {
	n := w.runway(v)
	from, t := v.At, w.Time
	driver := 7
	loaded := v.Stage == "Travel"
	if v.Kind == "Forklift" {
		driver = 8
	}
	dir := delta(from, v.Path[0])
	reverse := v.Reverse
	if v.Heading == (Point{-dir.X, -dir.Z}) {
		reverse = !reverse
	}
	for k, to := range v.Path[:n] {
		l := TravelLeg{Worker: driver, Vehicle: v.Kind, Start: t, From: from, To: to, Lane: v.Lane, Loaded: loaded, Accelerate: k == 0, Brake: k == n-1, Reverse: reverse, Out: bend(from, to, v.Path[k+1:])}
		if k > 0 && v.Motion[k-1].Out != (Point{}) {
			l.In = dir
		}
		if k == 0 && v.Bend != (Point{}) {
			l.In = v.Heading
		}
		t += 2
		if loaded && v.Kind == "Forklift" {
			t++
		}
		if l.Accelerate {
			t++
		}
		if l.Brake {
			t++
		}
		if l.In != (Point{}) || l.Out != (Point{}) {
			t++
		}
		l.End = t
		v.Motion = append(v.Motion, l)
		from = to
	}
	// A relief driver starts at the gate. Leave the truck parked and
	// the walk strip open instead of stranding a reservation mid-handoff.
	if w.stopBefore(t) {
		v.Motion = nil
		v.Wait++
		v.Reason = "Park for driver change"
		v.Due = w.Time + 1
		return
	}
	v.Due = v.Motion[0].End
}
