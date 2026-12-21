package plant

import "testing"

func TestOfferAtCutoff(t *testing.T) {
	w := World{Mode: "Portfolio", Site: &Site{}, Portfolio: &Portfolio{Selected: []string{"pump"}, RepeatPolicy: 2}, Cash: 12800, Market: &Market{Orders: []Contract{{Due: 180, Qty: 2}}, Jobs: []Job{
		{Order: 1, Recipe: pumps(), Arrival: 120}, {Order: 1, Recipe: pumps(), Arrival: 180},
	}}}
	if w.outlook(179)[0].Earned != 1 || w.outlook(180)[0].Qty != 2 {
		t.Fatal("inclusive cutoff")
	}
	w.Site.Reserved = 6400
	if o := w.outlook(180)[0]; o.Earned != 2 || o.Qty != 1 || o.Prepay != 6400 {
		t.Fatal(o)
	}
	w.Site.Reserved = w.Cash
	if w.outlook(180)[0].Qty != 0 {
		t.Fatal("spent reserved funds")
	}
	w.Market.Jobs[1].Arrival = 181
	if w.outlook(181)[0].Earned != 1 {
		t.Fatal("late delivery raised demand")
	}
}
