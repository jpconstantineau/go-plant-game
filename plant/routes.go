package plant

import (
	"fmt"
	"slices"
	"strings"
)

// A station consumes the previous output and each + separated purchased kit.
// Independent branches on drives, fans and packing machines stay explicit below.
type routeSpec struct{ family, account, codes, names, route string }

var routes = []routeSpec{
	{"Pumps", "Brookside Water", "pump heavy-pump marine-pump", "Standard pump|High-duty pump|Marine pump", "Saw+Shaft stock/Lathe/Grinder/Balancer+Impeller/Assembly+Housing and bearings+Seal and drive/Hydraulic test"},
	{"Geared drives", "Linden Motion", "drive heavy-drive offset-drive", "Compact drive|Heavy drive|Offset drive", "Lathe+Shaft blank/Grinder/Gear cutter+Gear blank/Deburr/Assembly+Housing and bearings+Motor/Run stand"},
	{"Metal cabinets", "Beacon Storage", "wall floor locker", "Wall cabinet|Floor cabinet|Locker", "Shear+Sheet/Punch/Deburr/Bender/Weld jig/Coater+Powder/Cure oven/Assembly+Hinges and lock/Test"},
	{"Tool carts", "Bayview Garage", "service bench tool-tower", "Service cart|Mobile bench|Drawer tower", "Shear+Sheet/Punch/Deburr/Bender/Weld jig/Coater+Powder/Cure oven/Assembly+Drawer kit+Casters and hardware/Roll test"},
	{"Office furniture", "Vale Offices", "desk workstation corner", "Desk|Workstation|Corner desk", "Panel saw+Board/Edge bander+Edging/Drill/Assembly+Legs and fasteners/Test"},
	{"Light fixtures", "Harbor Lighting", "strip panel cove", "Strip light|Panel light|Cove light", "Press+Finished sheet/Deburr/Assembly+Light module and optics/Wiring+Driver/Electrical test/Packer"},
	{"Ventilation fans", "Westwind Air", "table pedestal wall-fan", "Tabletop fan|Pedestal fan|Wall fan", "Press+Wire mesh/Balancer+Rotor/Assembly+Motor and mount/Wiring+Cord kit/Electrical test/Run stand"},
	{"Packing equipment", "Atlas Parcel", "sealer labeler coder", "Sealer|Labeler|Batch coder", "Mill+Blank/Wiring+Controls+Cable/Assembly+Process head and frame/Electrical test/Calibration"},
	{"Bicycle wheels", "Summit Cycles", "commuter cargo touring", "Commuter wheel|Cargo wheel|Touring wheel", "Roller+Rim extrusion/Rim joiner+Sleeve/Drill/Deburr/Lacing+Hub+Spokes and nipples/Truing/Tension gauge"},
	{"Storage systems", "Railway Supply", "shelf rack tier", "Shelf|Bin rack|Tiered rack", "Saw+Formed rail/Rail punch/Deburr/Coater+Powder/Cure oven/Assembly+Brackets and shelves/Fit gauge/Packer"},
	{"Tents", "Alpine Outfitters", "solo duo vestibule", "Solo tent|Family tent|Vestibule tent", "Fabric cutter+Fabric/Sewing+Zips and sleeves/Pitch bay+Pole and line kit/Test/Packer"},
	{"Weight benches", "Iron Athletics", "short-bench long-bench incline", "Short weight bench|Long weight bench|Adjustable weight bench", "Saw+Steel tube/Drill/Deburr/Coater+Powder/Cure oven/Assembly+Supports and feet+Pad and mount kit/Lock test"},
	{"Bicycle frames", "Vista Bikes", "small-frame large-frame custom-frame", "Short bicycle frame|Long bicycle frame|Custom bicycle frame", "Saw+Steel tubes/Mill/Weld jig+Dropouts and shell/Frame alignment/Coater+Powder/Cure oven/Fit gauge"},
	{"Camping tables", "Camp Life", "picnic family-table field", "Compact camping table|Family camping table|Offset camping table", "Panel saw+Board/Edge bander+Edging/Drill/Assembly+Folding frame and fittings/Lock test"},
	{"Kitchen cabinets", "Grove Kitchens", "base tall pantry", "Base cupboard|Tall cupboard|Pantry cupboard", "Panel saw+Board/Edge bander+Edging/Drill/Assembly+Fronts and hinges+Fittings/Fit gauge"},
	{"Range hoods", "Hearth Appliances", "hood wide-hood island", "Compact range hood|Wide range hood|Island hood", "Shear+Sheet/Punch/Deburr/Bender/Coater+Powder/Cure oven/Assembly+Fan and filter/Wiring+Controls/Electrical test/Run stand"},
	{"Stools", "Elm Living", "stool bar swivel", "Low stool|Bar stool|Swivel stool", "Fabric cutter+Cover fabric/Upholstery+Seat and foam/Assembly+Leg frame and fittings/Test"},
	{"Mounting brackets", "Forge Systems", "angle gusset channel", "Short bracket|Long bracket|Channel bracket", "Shear+Sheet/Punch/Deburr/Bender/Coater+Powder/Cure oven/Fit gauge/Packer"},
	{"Drill jigs", "Index Tooling", "jig long-jig multi-jig", "Compact drill jig|Long drill jig|Multi-hole jig", "Mill+Tool plate/Jig borer/Deburr/Bushing press+Guide bushings/Fit gauge"},
	{"Roller conveyors", "Parcel Works", "roller wide-roller pitch", "Short conveyor|Long conveyor|Close-pitch conveyor", "Saw+Channel rails/Drill/Deburr/Assembly+Roller sets+Crossmembers and bolts/Roll test"},
	{"Toggle clamps", "Fast Fixture", "toggle large-toggle reach", "Mini toggle clamp|Large toggle clamp|Long-reach clamp", "Press+Sheet/Deburr/Bender/Rivet press+Links and spindle+Pins/Lock test"},
	{"Shop stands", "Depot Service", "stand high-stand cradle", "Low shop stand|High shop stand|Cradle stand", "Saw+Steel tube/Drill/Deburr/Weld jig/Coater+Powder/Cure oven/Assembly+Adjustable head and lock/Lock test"},
	{"Radiators", "Metro Cooling", "compact-rad large-rad tow-rad", "Compact radiator|Large radiator|Towing radiator", "Assembly+Core+Gaskets and tanks/Tank crimper/Leak test"},
	{"Wire harnesses", "Road Electrics", "loom long-loom branch", "Short harness|Long harness|Branch harness", "Wire stripper+Wire/Terminal crimper+Terminals/Wiring+Connector shells and wrap/Circuit test"},
	{"Exhaust sections", "City Exhaust", "tail long-tail offset-tail", "Short tailpipe|Long tailpipe|Offset tailpipe", "Saw+Exhaust tube/Tube bender/Weld jig+Flange kit/Leak test"},
	{"Tow hitches", "Trail Towing", "hitch wide-hitch drop", "Compact hitch|Wide hitch|Drop hitch", "Saw+Cross tube/Weld jig+Formed mounting plates and receiver/Coater+Powder/Cure oven/Fit gauge"},
}

func init() {
	for _, r := range routes {
		buyers[r.family] = r.account
	}
}
func factoryProducts() []Product {
	out := make([]Product, 0, len(routes)*3)
	for _, spec := range routes {
		for variant, code := range strings.Fields(spec.codes) {
			r := Recipe{Code: code, Name: strings.Split(spec.names, "|")[variant], Family: spec.family, Revision: 1}
			steps := strings.Split(spec.route, "/")
			for i, stage := range steps {
				fields := strings.Split(stage, "+")
				var needs []string
				if i > 0 {
					switch {
					case spec.family == "Pumps" && i == 3, spec.family == "Geared drives" && i == 2, spec.family == "Packing equipment" && i == 1, spec.family == "Ventilation fans" && i == 1:
					// Separate workpiece, joined later.
					default:
						needs = append(needs, r.Steps[i-1].Output)
					}
				}
				if fields[0] == "Assembly" {
					switch spec.family {
					case "Pumps":
						needs = append(needs, r.Steps[2].Output)
					case "Geared drives":
						needs = append(needs, r.Steps[1].Output)
					case "Ventilation fans", "Packing equipment":
						needs = append(needs, r.Steps[0].Output)
					}
				}
				for _, part := range fields[1:] {
					item := code + " " + part
					r.Parts = append(r.Parts, item)
					needs = append(needs, item)
				}
				output := fmt.Sprintf("%s %02d %s", code, i+1, fields[0])
				if i == len(steps)-1 {
					output = "Passed"
				}
				minutes := 3 + variant
				switch fields[0] {
				case "Cure oven":
					minutes = 12
				case "Assembly", "Weld jig", "Sewing", "Grinder", "Calibration":
					minutes *= 2
				}
				r.Steps = append(r.Steps, task(fields[0], output, minutes, needs...))
			}
			r.Cost = int64(len(r.Parts)*1900 + variant*2300)
			r.Price = r.Cost + int64(32000+len(steps)*5200+variant*7000)
			out = append(out, Product{Recipe: r, Slots: min(2, variant+1), Lead: 6 + variant*3})
		}
	}
	return out
}

// Industry state is scoped to one leased hall.
func (w *World) developing(code string) bool {
	if w.Factory == nil || slices.Contains(w.Factory.Developed, code) {
		return false
	}
	for _, r := range routes {
		if strings.HasSuffix(r.codes, " "+code) {
			return true
		}
	}
	return false
}

// FactoryRoutes returns fresh recipes for documentation and coverage checks.
func FactoryRoutes() []Product {
	return (&World{Factory: &Industry{}, Mode: "Workshop"}).salesCatalog()
}
