package plant

import (
	"cmp"
	"slices"
)

type Phase int

const (
	Completion Phase = iota
	Arrival
	Availability
	Departure
	Deadline
	Decision
)

type Event struct {
	At      int
	Phase   Phase
	Subject int
}
type Timeline []Event

func (q *Timeline) Schedule(e Event) {
	pos, _ := slices.BinarySearchFunc(*q, e, func(a, b Event) int {
		return cmp.Or(cmp.Compare(a.At, b.At), cmp.Compare(a.Phase, b.Phase), cmp.Compare(a.Subject, b.Subject))
	})
	*q = slices.Insert(*q, pos, e)
}
func (q *Timeline) Resolve(now int, apply func(Event)) {
	for len(*q) > 0 && (*q)[0].At <= now {
		event := (*q)[0]
		*q = (*q)[1:]
		apply(event)
	}
}
