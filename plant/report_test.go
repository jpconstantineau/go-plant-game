package plant_test

import "testing"

func TestEvidence(t *testing.T) {
	s := lineTrial(t, "Grade")
	w := s.at(80)
	r := w.Report()
	if r.Cause != "Missing Seal A" || r.Resource != "Assembly" || r.Wait < 1 {
		t.Fatal(r)
	}
	s.reload()
	after := s.at(80).Report()
	if after.Cause != r.Cause || after.Wait != r.Wait {
		t.Fatal("lost wait")
	}
}
func TestWIP(t *testing.T) {
	s := lineTrial(t, "Truck")
	w := s.at(120)
	m := w.Observation.Current
	if m.WIPSeconds != 408*60 || m.Elapsed != 7200 || m.Completed != 12 || m.Machine[1].Busy != 72*60 {
		t.Fatal(m)
	}
	if m.WIPSeconds/m.Completed != 34*60 {
		t.Fatal("residence time mismatch")
	}
	w = s.at(481)
	if w.Observation.Previous.Elapsed != 28800 {
		t.Fatal("missing prior period")
	}
}
func TestBrief(t *testing.T) {
	r := lineTrial(t, "Truck")
	w := r.at(80)
	d := w.Report()
	if d.Evidence != "Order 1 · 10/12 received by 80 min" || d.Advice == "" {
		t.Fatal(d)
	}
}
func TestResearch(t *testing.T) {
	s := built(t)
	command(t, s, "Research", 5)
	w := command(t, s, "Advance", 1700)
	if w.Site.Lab.Effort != 300 || w.Site.Lab.Spent != 500 {
		t.Fatal(w.Site.Lab)
	}
	s.Close()
	s.Open(w.ID)
	command(t, s, "Research", 30)
	w = command(t, s, "Advance", 3300)
	if !w.Site.Lab.Qualified || w.Site.Lab.Spent != 1800 {
		t.Fatal(w.Site.Lab)
	}
}
func TestUpgrade(t *testing.T) {
	s := market(t, "Plant:pump,drive")
	command(t, s, "Staff", 9)
	command(t, s, "Template", 0)
	command(t, s, "Approve", 0)
	command(t, s, "Research", 30)
	w := command(t, s, "Advance", 4800)
	if !w.Site.Lab.Qualified {
		t.Fatal(w.Site.Lab)
	}
	command(t, s, "Upgrade", 1)
	w = command(t, s, "Advance", 12000)
	if !w.Site.Lab.Installed || w.Market.Jobs[0].Revision != 1 {
		t.Fatal(w.Site.Lab)
	}
	w = command(t, s, "Advance", 14400)
	if w.Market.Jobs[len(w.Market.Jobs)-1].Revision != 2 {
		t.Fatal("missing new method")
	}
}
func TestDrainBelt(t *testing.T) {
	s := shell(t)
	command(t, s, "Staff", 9)
	command(t, s, "Template", 0)
	command(t, s, "Conveyor", 1)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 1900)
	for w.Site.Belt.Slots == [3]int{} && w.Time < 3500 {
		w = command(t, s, "Advance", w.Time+8)
	}
	command(t, s, "Power", 0)
	command(t, s, "DrainBelt", 1)
	w = command(t, s, "Advance", w.Time+60)
	if w.Site.Belt.Live || w.Site.Belt.Slots != [3]int{} {
		t.Fatal(w.Site.Belt)
	}
	command(t, s, "Power", 100)
	command(t, s, "Advance", 8500)
	w = command(t, s, "Advance", 12000)
	if w.Line.Delivered != 12 {
		t.Fatal("lost cargo")
	}
}
func TestOrderTime(t *testing.T) {
	s := market(t, "Mixed")
	w := command(t, s, "Advance", 6000)
	m := w.Observation.Current
	if m.OrderCount != 1 || m.LeadMinutes != 70 || m.ShopCount != 2 || m.ShopMinutes <= 0 || m.ShopMinutes != m.WIPSeconds/60 {
		t.Fatal(m)
	}
}
func TestMethodComparison(t *testing.T) {
	for focus := range 2 {
		s := market(t, "Plant:pump,drive")
		command(t, s, "Staff", 9)
		command(t, s, "Template", 0)
		command(t, s, "Approve", 0)
		command(t, s, "Focus", focus)
		command(t, s, "Research", 30)
		command(t, s, "Advance", 4800)
		command(t, s, "Upgrade", 1)
		command(t, s, "Advance", 12000)
		w := command(t, s, "Advance", 19000)
		j := w.Market.Jobs[3]
		if j.Operations[1].Setup != 1+focus || j.Recipe.Steps[len(j.Operations)-1].Minutes != 3-focus || j.Arrival == 0 {
			t.Fatal(j.Operations, j.Arrival)
		}
		t.Log(focus, j.Arrival, w.Observation.Current.Shipped)
	}
}
