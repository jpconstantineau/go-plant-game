package plant

import (
	"slices"
	"testing"
)

func TestForkliftRoutingAndPassing(t *testing.T) {
	s := newSite(0)
	for _, p := range []Point{{0, 4}, {1, 4}, {2, 4}, {2, 5}, {1, 5}, {1, 6}, {2, 6}} {
		s.Layout = append(s.Layout, Asset{Kind: "Aisle", Point: p, State: "Live", Narrow: p == (Point{1, 4})})
	}
	// A cart can turn immediately at the single track. A forklift
	// carrying a pallet must run through and take the next bend.
	from, to := Point{0, 4}, Point{1, 5}
	cart := Vehicle{Kind: "Cart", At: from, Lane: 0}
	fork := Vehicle{Kind: "Forklift", At: Point{2, 4}, Lane: 1, Stage: "Travel"}
	if got := s.loadedPath(&cart, from, to); len(got) != 3 {
		t.Fatal(got)
	}
	if got := s.loadedPath(&fork, from, to); !slices.Equal(got, []Point{from, {1, 4}, {2, 4}, {2, 5}, to}) {
		t.Fatal(got)
	}
	fork.Motion = []TravelLeg{{From: fork.At, To: Point{1, 4}, Lane: 1}}
	s.Fleet = []Vehicle{cart, fork}
	w := World{Site: s}
	if w.obstruction(&s.Fleet[0], from, Point{1, 4}, nil) == "" {
		t.Fatal("opposed entry on single track")
	}
	s.Layout[1].Narrow = false
	if why := w.obstruction(&s.Fleet[0], from, Point{1, 4}, nil); why != "" {
		t.Fatal("separate tracks", why)
	}
	s.Fleet[1].Motion[0].Out = Point{0, 1}
	if w.obstruction(&s.Fleet[0], from, Point{1, 4}, nil) == "" {
		t.Fatal("occupied sweep")
	}
	w.People = []Person{{X: 1, Z: 9}}
	if w.startWalk(&w.People[0], Point{1, 4}, 2) {
		t.Fatal("walk into moving load")
	}
}
