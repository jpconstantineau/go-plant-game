package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"slices"
	"testing"
)

func TestInclusiveCutoff(t *testing.T) {
	var queue plant.Timeline
	for _, event := range []plant.Event{
		{At: 80, Phase: plant.Deadline, Subject: 1},
		{At: 80, Phase: plant.Departure, Subject: 1},
		{At: 80, Phase: plant.Arrival, Subject: 2},
		{At: 80, Phase: plant.Arrival, Subject: 1},
		{At: 81, Phase: plant.Completion, Subject: 4},
		{At: 80, Phase: plant.Completion, Subject: 3},
	} {
		queue.Schedule(event)
	}
	var order []int
	queue.Resolve(80, func(e plant.Event) { order = append(order, int(e.Phase)*10+e.Subject) })
	if !slices.Equal(order, []int{3, 11, 12, 31, 41}) || len(queue) != 1 {
		t.Fatal(order, queue)
	}
}
