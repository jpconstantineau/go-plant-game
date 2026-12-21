package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"testing"
)

func TestCatalog(t *testing.T) {
	s := plant.Library(t.TempDir())
	if len(s.Catalog()) != 20 {
		t.Fatal("catalog")
	}
	q, err := s.Estimate([]string{"pump", "drive", "pump"})
	if err != nil || q.Build != 940000 || q.Cash != 1209400 || len(q.Products) != 2 {
		t.Fatal(err, q)
	}
	full, err := s.Estimate([]string{"Pumps", "pump", "drive"})
	if err != nil || len(full.Products) != 3 {
		t.Fatal(err)
	}
	if _, err = s.Estimate([]string{"ghost"}); err == nil {
		t.Fatal("unknown product")
	}
	if plant.GrinderMinutes(40, 20, 0, 1)-450 != 60 || plant.GrinderMinutes(20, 10, 15, 2) != 450 {
		t.Fatal("load")
	}
}
func TestPortfolio(t *testing.T) {
	s := market(t, "Plant:pump,drive")
	w := command(t, s, "Template", 0)
	if w.Cash != 1209400 || w.Site.Quote != 940000 || w.Site.Approved {
		t.Fatal(w.Cash, w.Site.Quote)
	}
	if err := send(s, plant.Action{Kind: "Products", Tool: "pump,drive,wall"}); err == nil {
		t.Fatal("changed selection mid-draft")
	}
	command(t, s, "Approve", 0)
	command(t, s, "Staff", 9)
	w = command(t, s, "Advance", 3600)
	if w.Portfolio == nil || w.Market == nil {
		t.Fatal("no offer", w.Site.Progress)
	}
	if err := send(s, plant.Action{Kind: "Products", Tool: "drive,wall"}); err != nil {
		t.Fatal(err)
	}
	w = s.Snapshot().World
	if w.Portfolio.Grant <= 0 || len(w.Market.Jobs) != 2 || w.Market.Jobs[0].Recipe.Code != "pump" {
		t.Fatal(w.Portfolio)
	}
	command(t, s, "Approve", 0)
	w = command(t, s, "Advance", 7000)
	if w.Portfolio.Paid == 0 || w.Portfolio.Grant != 0 {
		t.Fatal(w.Portfolio)
	}
	if err := send(s, plant.Action{Kind: "Products", Tool: "drive"}); err != nil {
		t.Fatal(err)
	}
	if err := send(s, plant.Action{Kind: "Products", Tool: "drive,wall"}); err != nil {
		t.Fatal(err)
	}
	if s.Snapshot().World.Portfolio.Grant != 0 {
		t.Fatal("duplicate grant")
	}
}
func TestEachProduct(t *testing.T) {
	for _, p := range plant.Library("").Catalog() {
		t.Run(p.Recipe.Code, func(t *testing.T) {
			s := market(t, "Plant:"+p.Recipe.Code)
			command(t, s, "Template", 0)
			command(t, s, "Staff", 9)
			command(t, s, "Approve", 0)
			w := command(t, s, "Advance", 5400)
			if w.Market == nil || len(w.Market.Orders) != 1 {
				t.Fatal("no order")
			}
			s.Close()
			if _, err := s.Open(w.ID); err != nil {
				t.Fatal(err)
			}
			w = command(t, s, "Advance", 10800)
			j := w.Market.Jobs[0]
			if w.Market.Orders[0].Received != 1 || j.Recipe.Code != p.Recipe.Code {
				t.Fatal(j)
			}
			for _, op := range j.Operations {
				if op.Output == 0 || len(op.Inputs) == 0 {
					t.Fatal(op)
				}
			}
			if w.Market.Lots[j.Operations[len(j.Operations)-1].Output-1].Cost != p.Recipe.Cost || w.Validate() != nil {
				t.Fatal("bad cost")
			}
		})
	}
}
func TestConstraints(t *testing.T) {
	run := func(code, k string, value int) plant.World {
		s := market(t, "Plant:"+code)
		command(t, s, "Template", 0)
		command(t, s, "Staff", 9)
		command(t, s, "Approve", 0)
		command(t, s, k, value)
		return command(t, s, "Advance", 6000)
	}
	if w := run("wall,service", "Waste", 0); w.Market.Orders[0].Received != 0 || w.Portfolio.Wait == "" {
		t.Fatal("coated without disposal")
	}
	if w := run("desk,workstation", "Vehicle", 1); w.Market.Orders[1].Received != 0 || w.Market.Orders[0].Received != 1 {
		t.Fatal("oversized load")
	}
	if w := run("table", "Balance", 1); w.Portfolio.ReworkMinutes == 0 {
		t.Fatal("failed balance did not consume capacity")
	}
	if w := run("rack", "Staging", 1); w.Market.Orders[0].Received != 0 {
		t.Fatal("overfilled bay")
	}
	if w := run("strip", "Driver", 90); w.Market.Orders[0].Received != 0 {
		t.Fatal("missing driver ignored")
	}
}
func TestRetire(t *testing.T) {
	s := market(t, "Plant:pump")
	command(t, s, "Template", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	command(t, s, "Advance", 1200)
	command(t, s, "Stock", 1)
	w := command(t, s, "Advance", 1500)
	if len(w.Market.Jobs) != 2 {
		t.Fatal(w.Market.Jobs)
	}
	command(t, s, "Retire", 1)
	if err := send(s, plant.Action{Kind: "Products", Tool: "heavy-pump"}); err != nil {
		t.Fatal(err)
	}
	w = command(t, s, "Advance", 3600)
	if !w.Market.Jobs[1].Cancelled || w.Market.Jobs[0].Cancelled {
		t.Fatal("uncommitted retirement")
	}
}
func TestCombined(t *testing.T) {
	s := market(t, "Plant:Pumps,Geared drives,Metal cabinets,Tool carts,Office furniture,Light fixtures,Ventilation fans,Packing equipment,Bicycle wheels,Storage systems")
	w := command(t, s, "Template", 0)
	if len(w.Portfolio.Products) != 20 {
		t.Fatal("selection")
	}
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	for _, n := range []int{7200, 14400, 21600, 28800} {
		w = command(t, s, "Advance", n)
	}
	if len(w.Market.Orders) < 20 {
		t.Fatal("orders")
	}
	for _, o := range w.Market.Orders[:20] {
		if o.Received != 1 {
			t.Fatal(o, w.Portfolio.Wait)
		}
	}
}
func TestSharedQuote(t *testing.T) {
	s := market(t, "Plant:pump,drive,heavy-drive,desk,workstation")
	command(t, s, "Template", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 7200)
	w = command(t, s, "Advance", 11400)
	for i, j := range w.Market.Jobs[:5] {
		o := w.Market.Orders[i]
		if j.Arrival == 0 || o.Quoted != j.Arrival || o.Quoted > o.Due {
			t.Fatal(i, j.Arrival, o)
		}
	}
}
func TestLaunchForecast(t *testing.T) {
	s := plant.Library("")
	q, err := s.Estimate([]string{"Pumps", "Geared drives", "Metal cabinets", "Tool carts", "Office furniture", "Light fixtures", "Ventilation fans", "Packing equipment", "Bicycle wheels", "Storage systems"})
	if err != nil || q.CapacityNote == "" || q.Minutes["Grinder"] < 43 || q.Cash < q.Build+q.Inputs+q.Payroll {
		t.Fatal(err, q)
	}
}
func TestCarrierPath(t *testing.T) {
	s := market(t, "Plant:pump,drive")
	command(t, s, "Template", 0)
	command(t, s, "Staff", 9)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 2100)
	if len(w.Site.Fleet) != 2 || w.Site.Fleet[1].Trips == 0 {
		t.Fatal("inbound kits did not travel")
	}
	command(t, s, "Staff", 0)
	w = command(t, s, "Advance", 7200)
	if w.Site.Fleet[0].Trips != 2 || w.Market.Orders[0].Received != 1 {
		t.Fatal("freeze hiring interrupted current work")
	}
}
func TestActiveUtility(t *testing.T) {
	s := market(t, "Plant:pump")
	command(t, s, "Staff", 9)
	command(t, s, "Template", 0)
	command(t, s, "Approve", 0)
	w := command(t, s, "Advance", 1200)
	for w.Time < 3000 && w.Market.Jobs[0].Operations[0].End == 0 {
		w = command(t, s, "Advance", w.Time+60)
	}
	j := w.Market.Jobs[0]
	end := j.Operations[0].End
	command(t, s, "Power", 0)
	w = command(t, s, "Advance", w.Time+300)
	op := w.Market.Jobs[0].Operations[0]
	if op.Output != 0 || op.End != end+5 || w.Site.Usage[0] != 0 {
		t.Fatal("unpowered progress", op)
	}
	command(t, s, "Power", 100)
	w = command(t, s, "Advance", 7200)
	if w.Market.Orders[0].Received != 1 {
		t.Fatal("did not recover")
	}
}
func TestReplenishment(t *testing.T) {
	s := market(t, "Plant:pump")
	command(t, s, "Staff", 9)
	command(t, s, "Template", 0)
	command(t, s, "Approve", 0)
	command(t, s, "Advance", 1800)
	command(t, s, "Stock", 1)
	a := command(t, s, "Advance", 7200)
	if len(a.Market.Jobs) != 2 || a.Market.Jobs[1].Ready == 0 {
		t.Fatal("missing safety stock")
	}
	w := command(t, s, "Advance", 14400)
	if len(w.Market.Jobs) != 3 || w.Market.Jobs[1].Order != 2 || w.Market.Jobs[2].Order != 0 || w.Market.Jobs[1].Ready != a.Market.Jobs[1].Ready {
		t.Fatal("did not use existing stock")
	}
}
