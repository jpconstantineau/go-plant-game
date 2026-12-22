package plant

import (
	"errors"
	"fmt"
	"slices"
)

// The leased hall includes an assembly bench and test station.
// The crew can sell basic kits even if no specialist machines are purchased.
func (w *World) openWorkshop() {
	s := w.Site
	s.Target = 9
	s.Crossing.Lanes = 2
	if err := s.template(); err != nil {
		panic(err)
	}
	s.Layout = slices.DeleteFunc(s.Layout, func(a Asset) bool { return a.Kind == "Saw" || a.Kind == "Grinder" })
	for i := range s.Layout {
		s.Layout[i].State = "Live"
		s.Layout[i].Cost = 0
	}
	s.Quote = 0
	s.Progress = "Leased hall · assembly and testing"
	w.manage()
}

func (w *World) salesCatalog() []Product {
	all := Library("").Catalog()
	if w.Factory != nil {
		all = factoryProducts()
	}
	if w.Mode != "Workshop" {
		return all
	}
	kit := Product{Recipe: Recipe{Code: "kit", Name: "Seal kit", Family: "Bench work", Revision: 1, Cost: 1400, Price: 4300, Parts: []string{"Seal", "Sleeve"}, Steps: []Step{
		task("Assembly", "Fitted seal", 4, "Seal", "Sleeve"), task("Test", "Passed", 2, "Fitted seal"),
	}}, Slots: 1, Lead: 4}
	if w.Factory != nil {
		kit.Recipe.Price = 21500
	}
	return append(all, kit)
}

// Workshop machines occupy paid, connected ports. The remaining hall is
// leased infrastructure. Every specialist tool comes from the recipe catalog.
type MachineOffer struct {
	Waiting, Running, Feeding, Changing int
	Tool                                string
	Cost                                int64
}

func (w *World) machinesForSale() []MachineOffer {
	seen := map[string]bool{}
	var result []MachineOffer
	for _, p := range w.salesCatalog() {
		for _, op := range p.Recipe.Steps {
			if seen[op.Tool] {
				continue
			}
			seen[op.Tool] = true
			cost := prices[op.Tool]
			if cost == 0 {
				cost = 500 + int64(op.Minutes)*50
			}
			result = append(result, MachineOffer{Tool: op.Tool, Cost: cost * 100})
		}
	}
	return append(result, MachineOffer{Tool: "Dispatch rack", Cost: 45000}, MachineOffer{Tool: "Maintenance bay", Cost: 95000}, MachineOffer{Tool: "Transfer belt", Cost: 70000})
}

func supportTool(tool string) bool {
	return tool == "Dispatch rack" || tool == "Maintenance bay" || tool == "Transfer belt"
}

func (w *World) buildWorkshop(a Action) error {
	s := w.Site
	if s.Expanding {
		return errors.New("east hall under construction")
	}
	draft := s.clone()
	switch a.Tool {
	case "Production bay":
		if err := draft.addBay(Point{a.X, a.Z}); err != nil {
			return err
		}
	case "East hall":
		if err := draft.expand(); err != nil {
			return err
		}
	default:
		var cost int64
		for _, offer := range w.machinesForSale() {
			if a.Tool == offer.Tool {
				cost = offer.Cost
			}
		}
		if cost == 0 {
			return errors.New("unknown machine")
		}
		for _, b := range s.Layout {
			if b.Kind == a.Tool && supportTool(a.Tool) {
				return errors.New("machine already on site")
			}
		}
		width := 1
		if slices.Contains(equipment[:], a.Tool) {
			width = 2
		}
		for _, cell := range s.Layout {
			if cell.Kind != "Aisle" || (cell.State != "Live" && !cell.Bay) || cell.Z <= 3 || cell.X+width > s.width() {
				continue
			}
			point := Point{cell.X, cell.Z - 1}
			if (a.X != 0 || a.Z != 0) && point != (Point{a.X, a.Z}) {
				continue
			}
			if len(s.path("Services", gate, cell.Point, !cell.Bay)) == 0 || len(s.path("Aisle", gate, cell.Point, !cell.Bay)) == 0 {
				continue
			}
			vacant := true
			for _, b := range s.Layout {
				for i := 0; i < width; i++ {
					if b.contains(Point{point.X + i, point.Z}) {
						vacant = false
					}
				}
			}
			if !vacant {
				continue
			}
			draft.Layout = append(draft.Layout, Asset{Kind: a.Tool, Point: point, State: "Draft", Port: cell.Point, Width: width, Depth: 1, Cost: cost})
			draft.Quote += cost
			break
		}
		if draft.Quote == s.Quote {
			return errors.New("choose a free bay along the powered aisle or extend the hall")
		}
	}
	if draft.Quote+100000 > w.Cash {
		return errors.New("purchase would use the crew’s $1,000 operating reserve")
	}
	if a.Tool != "Production bay" && a.Tool != "East hall" && !supportTool(a.Tool) {
		p := w.Portfolio
		if p.Serial == nil {
			p.Serial = map[string]int{}
		}
		n := p.Serial[a.Tool]
		if n == 0 && s.asset(a.Tool) != nil {
			n = 1
		} // leased benches and pre-numbering saves
		n++
		p.Serial[a.Tool] = n
		if n > 1 {
			draft.Layout[len(draft.Layout)-1].Unit = fmt.Sprintf("%s #%d", a.Tool, n)
		}
	}
	draft.Reserved = draft.Quote
	draft.Approved = true
	draft.Progress = "Installer scheduled · " + a.Tool
	*s = *draft
	return nil
}

// Discovery happens on commissioning. The sales desk can only offer complete
// routes and never asks the player to choose the product or its volume.
func (w *World) discover() {
	p := w.Portfolio
	var products []string
	for _, product := range w.salesCatalog() {
		if product.Recipe.Code != "kit" && !w.developing(product.Recipe.Code) && len(w.missingTools(product.Recipe)) == 0 {
			products = append(products, product.Recipe.Code)
		}
	}
	if len(products) == 0 {
		products = []string{"kit"}
	}
	if !slices.Equal(p.Selected, products) { // React to a changed floor once.
		p.Selected = products
		p.NextOrder = w.Time/60 + 1
		w.Site.Status = fmt.Sprintf("Crew found %d products for this floor", len(products))
	}
}

func (w *World) requestRemoval(tool string) error {
	p := w.Portfolio
	if !(slices.Contains(p.Tools, tool) || supportTool(tool) && w.Site.asset(tool) != nil) || tool == "Assembly" || tool == "Test" || slices.Contains(p.Retiring, tool) {
		return errors.New("choose a commissioned specialist machine")
	}
	p.Retiring = append(slices.Clone(p.Retiring), tool)
	return nil
}

func (w *World) removeIdleTools() {
	p, s := w.Portfolio, w.Site
	for _, tool := range slices.Clone(p.Retiring) {
		a := s.asset(tool)
		if a == nil {
			continue
		}
		busy := a.RepairLeft > 0 || tool == "Transfer belt" && s.Transfer.Lot != 0
		for _, j := range w.Market.Jobs {
			if j.Depart > 0 || j.Cancelled {
				continue
			}
			for i, op := range j.Operations {
				if (op.Start > 0 || op.Station != "") && j.station(i) == tool || op.Start == 0 && j.Recipe.Steps[i].Tool == a.Kind && !w.canRoute(a.Kind) {
					busy = true
					break
				}
			}
			if busy {
				break
			}
		}
		if tool == "Dispatch rack" && w.dockUsed() > 0 {
			busy = true
		}
		if tool == "Maintenance bay" && w.repairTarget() != nil {
			busy = true
		}
		if busy {
			continue
		}
		if tool == "Transfer belt" {
			s.Transfer = Vehicle{}
			s.BeltPowered = false
		}
		if tool == "Dispatch rack" {
			p.Staging = 2
		}
		w.pay("Salvage "+tool, a.Cost/4)
		s.Layout = slices.DeleteFunc(s.Layout, func(a Asset) bool { return a.key() == tool })
		p.Retiring = slices.DeleteFunc(slices.Clone(p.Retiring), func(k string) bool { return k == tool })
		p.Tools = slices.DeleteFunc(slices.Clone(p.Tools), func(k string) bool { return k == tool })
		delete(w.Market.Last, tool)
		// Preserve the other operators' station assignments when a unit is removed.
		for i := 10; i < len(w.People); i++ {
			if w.People[i].Role == tool {
				w.People[i].Role = "Workshop relief"
			}
		}
	}
}

// Rotate inquiries as the shop develops. An existing customer waits for
// their previous delivery. The shipping crew takes at most two new accounts
// per review, and gives different accounts the first chance next time.
func (w *World) customerInquiries(all []Product, t int, trust map[string]int) ([]Product, map[string]string) {
	p := w.Portfolio
	var matching, offers []Product
	pending := w.openAccounts(t)
	for _, product := range all {
		if slices.Contains(p.Selected, product.Recipe.Code) {
			matching = append(matching, product)
		}
	}
	alternatives := map[string]string{}
	deferred := map[string]bool{}
	for _, r := range matching {
		if pending[r.Recipe.Code] != 0 || trust[buyers[r.Recipe.Family]] >= 85 {
			continue
		}
		// Buyers have explicitly authorized a simpler future requirement
		// for these two pairs. Never replace a part on a booked contract.
		basic := ""
		switch r.Recipe.Code {
		case "heavy-pump":
			basic = "pump"
		case "heavy-drive":
			basic = "drive"
		default:
			continue
		}
		if pending[basic] != 0 || !slices.Contains(p.Selected, basic) {
			continue
		}
		for k := len(w.Market.Orders) - 1; k >= 0; k-- {
			o := w.Market.Orders[k]
			if o.AlternativeFor == r.Recipe.Name {
				break
			}
			if o.Customer != r.Recipe.Name {
				continue
			}
			if o.Missed && o.Received == o.Qty {
				alternatives[basic] = r.Recipe.Name
				deferred[r.Recipe.Code] = true
			}
			break
		}
	}
	for i := range matching {
		product := matching[(2*p.Round+i)%len(matching)]
		if deferred[product.Recipe.Code] {
			continue
		}
		if pending[product.Recipe.Code] == 0 {
			offers = append(offers, product)
		}
		if len(offers) == 2 {
			break
		}
	}
	return offers, alternatives
}
