package plant

import (
	"fmt"
	"slices"
)

type Product struct {
	Recipe      Recipe
	Package     int64
	Resource    string
	Slots, Lead int
}
type Estimate struct {
	CapacityNote                          string
	Minutes                               map[string]int
	Products                              []string
	Families, Tools                       []string
	Build, Inputs, Payroll, Reserve, Cash int64
}

func (s *Session) Catalog() []Product {
	return []Product{
		{Recipe{"pump", "Standard pump", "Pumps", 1, 6400, 10000, []string{"pump Blank", "pump Housing", "pump Seal"}, []Step{task("Saw", "Cut", 4, "pump Blank"), task("Grinder", "Ground", 6, "Cut"), task("Assembly", "Pump", 5, "Ground", "pump Housing", "pump Seal"), task("Test", "Passed", 3, "Pump")}}, 320000, "Grinder", 1, 6},
		{Recipe{"heavy-pump", "High-duty pump", "Pumps", 1, 9200, 14000, []string{"heavy-pump Blank", "heavy-pump Housing", "heavy-pump Seal"}, []Step{task("Saw", "Cut", 4, "heavy-pump Blank"), task("Grinder", "Ground", 12, "Cut"), task("Assembly", "Pump", 5, "Ground", "heavy-pump Housing", "heavy-pump Seal"), task("Test", "Passed", 3, "Pump")}}, 320000, "Grinder", 2, 10},
		{Recipe{"drive", "Compact drive", "Geared drives", 1, 9000, 18000, []string{"drive Blank", "drive Gear blank", "drive Bearings", "drive Motor"}, []Step{task("Lathe", "Turned", 4, "drive Blank"), task("Grinder", "Ground", 10, "Turned"), task("Gear cutter", "Gear", 5, "drive Gear blank"), task("Assembly", "Drive", 5, "Ground", "Gear", "drive Bearings", "drive Motor"), task("Test", "Passed", 3, "Drive")}}, 440000, "Grinder", 1, 6},
		{Recipe{"heavy-drive", "Heavy drive", "Geared drives", 1, 14500, 26500, []string{"heavy-drive Blank", "heavy-drive Gear blank", "heavy-drive Bearings", "heavy-drive Motor"}, []Step{task("Lathe", "Turned", 4, "heavy-drive Blank"), task("Grinder", "Ground", 15, "Turned"), task("Gear cutter", "Gear", 5, "heavy-drive Gear blank"), task("Assembly", "Drive", 5, "Ground", "Gear", "heavy-drive Bearings", "heavy-drive Motor"), task("Test", "Passed", 3, "Drive")}}, 440000, "Grinder", 2, 10},
		{Recipe{"wall", "Wall cabinet", "Metal cabinets", 1, 4500, 8500, []string{"wall Sheet", "wall Hinges", "wall Lock", "wall Paint"}, []Step{task("Shear", "Panel", 4, "wall Sheet"), task("Bender", "Bent", 5, "Panel"), task("Coater", "Finish", 4, "Bent", "wall Paint"), task("Assembly", "Cabinet", 5, "Finish", "wall Hinges", "wall Lock"), task("Test", "Passed", 2, "Cabinet")}}, 360000, "Bender", 1, 6},
		{Recipe{"floor", "Floor cabinet", "Metal cabinets", 1, 7600, 14500, []string{"floor Sheet", "floor Hinges", "floor Lock", "floor Paint"}, []Step{task("Shear", "Panel", 4, "floor Sheet"), task("Bender", "Bent", 8, "Panel"), task("Coater", "Finish", 4, "Bent", "floor Paint"), task("Assembly", "Cabinet", 5, "Finish", "floor Hinges", "floor Lock"), task("Test", "Passed", 2, "Cabinet")}}, 360000, "Bender", 2, 10},
		{Recipe{"service", "Service cart", "Tool carts", 1, 8000, 15000, []string{"service Steel", "service Paint", "service Drawer", "service Casters", "service Hardware"}, []Step{task("Shear", "Panel", 4, "service Steel"), task("Bender", "Frame", 7, "Panel"), task("Coater", "Finish", 4, "Frame", "service Paint"), task("Assembly", "Cart", 6, "Finish", "service Drawer", "service Casters", "service Hardware"), task("Test", "Passed", 2, "Cart")}}, 390000, "Bender", 1, 6},
		{Recipe{"bench", "Mobile bench", "Tool carts", 1, 11500, 22000, []string{"bench Steel", "bench Paint", "bench Drawer", "bench Casters", "bench Hardware"}, []Step{task("Shear", "Panel", 4, "bench Steel"), task("Bender", "Frame", 11, "Panel"), task("Coater", "Finish", 4, "Frame", "bench Paint"), task("Assembly", "Cart", 6, "Finish", "bench Drawer", "bench Casters", "bench Hardware"), task("Test", "Passed", 2, "Cart")}}, 390000, "Bender", 2, 10},
		{Recipe{"desk", "Desk", "Office furniture", 1, 5000, 11000, []string{"desk Board", "desk Edging", "desk Legs", "desk Fasteners"}, []Step{task("Panel saw", "Top", 3, "desk Board"), task("Edge bander", "Edged", 5, "Top", "desk Edging"), task("Drill", "Drilled", 4, "Edged"), task("Assembly", "Desk", 6, "Drilled", "desk Legs", "desk Fasteners"), task("Test", "Passed", 2, "Desk")}}, 300000, "Edge bander", 1, 6},
		{Recipe{"workstation", "Workstation", "Office furniture", 1, 8800, 17500, []string{"workstation Board", "workstation Edging", "workstation Legs", "workstation Fasteners"}, []Step{task("Panel saw", "Top", 3, "workstation Board"), task("Edge bander", "Edged", 9, "Top", "workstation Edging"), task("Drill", "Drilled", 4, "Edged"), task("Assembly", "Desk", 6, "Drilled", "workstation Legs", "workstation Fasteners"), task("Test", "Passed", 2, "Desk")}}, 300000, "Edge bander", 2, 10},
		{Recipe{"strip", "Strip light", "Light fixtures", 1, 2200, 4500, []string{"strip Sheet", "strip Light module", "strip Driver"}, []Step{task("Press", "Enclosure", 3, "strip Sheet"), task("Assembly", "Wired", 4, "Enclosure", "strip Light module", "strip Driver"), task("Electrical test", "Lit", 3, "Wired"), task("Packer", "Passed", 2, "Lit")}}, 240000, "Electrical test", 1, 6},
		{Recipe{"panel", "Panel light", "Light fixtures", 1, 3400, 7500, []string{"panel Sheet", "panel Light module", "panel Driver"}, []Step{task("Press", "Enclosure", 3, "panel Sheet"), task("Assembly", "Wired", 4, "Enclosure", "panel Light module", "panel Driver"), task("Electrical test", "Lit", 5, "Wired"), task("Packer", "Passed", 2, "Lit")}}, 240000, "Electrical test", 2, 10},
		{Recipe{"table", "Tabletop fan", "Ventilation fans", 1, 4100, 8000, []string{"table Wire", "table Rotor", "table Motor", "table Stand"}, []Step{task("Press", "Guard", 3, "table Wire"), task("Balancer", "Balanced", 4, "table Rotor"), task("Assembly", "Fan", 4, "Balanced", "Guard", "table Motor", "table Stand"), task("Test", "Passed", 3, "Fan")}}, 300000, "Balancer", 1, 6},
		{Recipe{"pedestal", "Pedestal fan", "Ventilation fans", 1, 6400, 12500, []string{"pedestal Wire", "pedestal Rotor", "pedestal Motor", "pedestal Stand"}, []Step{task("Press", "Guard", 3, "pedestal Wire"), task("Balancer", "Balanced", 8, "pedestal Rotor"), task("Assembly", "Fan", 4, "Balanced", "Guard", "pedestal Motor", "pedestal Stand"), task("Test", "Passed", 3, "Fan")}}, 300000, "Balancer", 2, 10},
		{Recipe{"sealer", "Sealer", "Packing equipment", 1, 16000, 31000, []string{"sealer Blank", "sealer Controls", "sealer Cable"}, []Step{task("Mill", "Mount", 6, "sealer Blank"), task("Wiring", "Harness", 4, "sealer Controls", "sealer Cable"), task("Assembly", "Machine", 6, "Mount", "Harness"), task("Calibration", "Passed", 12, "Machine")}}, 480000, "Calibration", 1, 6},
		{Recipe{"labeler", "Labeler", "Packing equipment", 1, 19000, 36500, []string{"labeler Blank", "labeler Controls", "labeler Cable"}, []Step{task("Mill", "Mount", 6, "labeler Blank"), task("Wiring", "Harness", 4, "labeler Controls", "labeler Cable"), task("Assembly", "Machine", 6, "Mount", "Harness"), task("Calibration", "Passed", 16, "Machine")}}, 480000, "Calibration", 2, 10},
		{Recipe{"commuter", "Commuter wheel", "Bicycle wheels", 1, 3000, 6500, []string{"commuter Strip", "commuter Hub", "commuter Spokes"}, []Step{task("Roller", "Rim", 4, "commuter Strip"), task("Assembly", "Wheel", 6, "Rim", "commuter Hub", "commuter Spokes"), task("Truing", "True", 6, "Wheel"), task("Test", "Passed", 3, "True")}}, 250000, "Truing", 1, 6},
		{Recipe{"cargo", "Cargo wheel", "Bicycle wheels", 1, 5000, 10500, []string{"cargo Strip", "cargo Hub", "cargo Spokes"}, []Step{task("Roller", "Rim", 4, "cargo Strip"), task("Assembly", "Wheel", 6, "Rim", "cargo Hub", "cargo Spokes"), task("Truing", "True", 10, "Wheel"), task("Test", "Passed", 3, "True")}}, 250000, "Truing", 2, 10},
		{Recipe{"shelf", "Shelf", "Storage systems", 1, 6000, 11500, []string{"shelf Rail", "shelf Paint", "shelf Brackets"}, []Step{task("Saw", "Rails", 4, "shelf Rail"), task("Rail punch", "Punched", 4, "Rails"), task("Coater", "Finish", 5, "Punched", "shelf Paint"), task("Assembly", "Frame", 4, "Finish", "shelf Brackets"), task("Packer", "Passed", 3, "Frame")}}, 350000, "Rail punch", 1, 6},
		{Recipe{"rack", "Bin rack", "Storage systems", 1, 9500, 18500, []string{"rack Rail", "rack Paint", "rack Brackets"}, []Step{task("Saw", "Rails", 4, "rack Rail"), task("Rail punch", "Punched", 7, "Rails"), task("Coater", "Finish", 5, "Punched", "rack Paint"), task("Assembly", "Frame", 4, "Finish", "rack Brackets"), task("Packer", "Passed", 3, "Frame")}}, 350000, "Rail punch", 2, 10},
	}
}
func validateRecipe(p Product) error {
	r := p.Recipe
	if p.Slots <= 0 || p.Lead < 1 || r.Cost <= 0 || r.Price <= 0 || len(r.Parts) == 0 || len(r.Steps) == 0 {
		return fmt.Errorf("missing terms for %s", r.Code)
	}
	available := map[string]bool{}
	for _, part := range r.Parts {
		available[part] = true
	}
	for _, step := range r.Steps {
		if step.Minutes <= 0 || step.Tool == "" || available[step.Output] {
			return fmt.Errorf("invalid step in %s", r.Code)
		}
		for _, need := range step.Needs {
			if !available[need] {
				return fmt.Errorf("missing or circular input %s", need)
			}
		}
		available[step.Output] = true
	}
	if !available["Passed"] {
		return fmt.Errorf("missing saleable output")
	}
	return nil
}
func (s *Session) Estimate(selection []string) (Estimate, error) {
	q := Estimate{Build: 300000, Minutes: map[string]int{}}
	var maxLoad, total, lead int
	var critical string
	catalog := s.Catalog()
	for _, code := range selection {
		found := false
		for _, p := range catalog {
			if p.Recipe.Code == code || p.Recipe.Family == code {
				found = true
				break
			}
		}
		if !found {
			return q, fmt.Errorf("unknown selection %s", code)
		}
	}
	for _, p := range catalog {
		r := p.Recipe
		if !slices.Contains(selection, r.Code) && !slices.Contains(selection, r.Family) {
			continue
		}
		if err := validateRecipe(p); err != nil {
			return q, err
		}
		q.Products = append(q.Products, r.Code)
		q.Inputs += 4 * r.Cost
		if !slices.Contains(q.Families, r.Family) {
			q.Families = append(q.Families, r.Family)
			q.Build += p.Package
			if slices.Contains(q.Tools, p.Resource) {
				switch p.Resource {
				case "Grinder":
					q.Build -= 120000
				case "Bender":
					q.Build -= 80000
				}
			}
		}
		lead = max(lead, p.Lead)
		for _, step := range r.Steps {
			setup := 0
			if q.Minutes[step.Tool] > 0 {
				setup = 2
			}
			total += step.Minutes + setup
			q.Minutes[step.Tool] += step.Minutes + setup
			if q.Minutes[step.Tool] > maxLoad {
				critical = step.Tool
				maxLoad = q.Minutes[step.Tool]
			}
			if !slices.Contains(q.Tools, step.Tool) {
				q.Tools = append(q.Tools, step.Tool)
			}
		}
	}
	if len(q.Products) == 0 {
		return q, fmt.Errorf("choose at least one product")
	}
	q.CapacityNote = fmt.Sprintf("First batch · %s %d min · %d machine-minutes total · longest supply lead %d min.", critical, maxLoad, total, lead)
	if maxLoad+lead > 150 || total > 360 {
		q.CapacityNote += " Phase the launch or expect later pickups. Shared capacity is tight."
	}
	q.Payroll = 30000 + int64(len(q.Families))*10000
	base := q.Build + q.Inputs + q.Payroll
	q.Reserve = ((base*15 + 9999) / 10000) * 100
	q.Cash = base + q.Reserve
	return q, nil
}
func GrinderMinutes(standard, heavy, drives, setups int) int {
	return 6*standard + 12*heavy + 10*drives + 30*setups
}
