package plant

import "errors"

type Conveyor struct {
	Planned, Live, Powered, Blocked bool
	Slots                           [3]int
	Seconds, Moved                  int
	Start                           Point
}

func (s *Site) fitBelt() error {
	if s.Approved || s.Belt.Live || s.Belt.Planned {
		return errors.New("conveyor already booked or project locked")
	}
	var a, b *Asset
	for i, x := range s.Layout {
		if x.Kind == "Saw" {
			a = &s.Layout[i]
		}
		if x.Kind == "Grinder" {
			b = &s.Layout[i]
		}
	}
	if a == nil || b == nil || a.State != "Draft" || b.State != "Draft" || b.Port.X != a.Port.X+3 || b.Port.Z != a.Port.Z || len(s.path("Aisle", a.Port, b.Port, false)) != 4 {
		return errors.New("draft an eastbound three-cell connection from saw to grinder first")
	}
	s.Belt = Conveyor{Planned: true, Start: a.Port}
	s.Quote += 35000
	return nil
}
func (b *Conveyor) Tick(power, exit bool) int {
	if !power {
		return 0
	}
	b.Blocked = b.Slots[2] > 0 && !exit
	if b.Slots == [3]int{} {
		b.Seconds = 0
		return 0
	}
	if b.Seconds < 10 {
		b.Seconds++
	}
	if b.Seconds < 10 {
		return 0
	}
	out := 0
	if exit && b.Slots[2] != 0 {
		out = b.Slots[2]
		b.Slots[2] = 0
		b.Moved++
	}
	for i := 2; i > 0; i-- {
		if b.Slots[i] == 0 {
			b.Slots[i] = b.Slots[i-1]
			b.Slots[i-1] = 0
		}
	}
	if !b.Blocked {
		b.Seconds = 0
	}
	return out
}
