package plant

import "testing"

func TestPrepaidIntent(t *testing.T) {
	w := World{Mode: "Mixed", People: []Person{{ID: 1}}}
	w.openMarket()
	m := w.Market
	start := w.Cash
	w.buy(&m.Jobs[0])
	w.buy(&m.Jobs[0])
	if start-w.Cash != pumps().Cost || len(m.Lots) != 3 {
		t.Fatal("duplicated prepaid inputs")
	}
	m.addJob(pumps(), 1)
	w.buy(&m.Jobs[2])
	if start-w.Cash != 2*pumps().Cost || len(m.Lots) != 6 {
		t.Fatal("lost deliberate purchase")
	}
}
