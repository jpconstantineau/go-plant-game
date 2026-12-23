package plant

import (
	"errors"
	"slices"
)

type Hire struct {
	Role string
	Due  int
}
type Site struct {
	Greenfield                                                                  bool    `json:",omitempty"`
	Transfer                                                                    Vehicle `json:",omitzero"`
	BeltPowered                                                                 bool    `json:",omitempty"`
	ServiceWait                                                                 int     `json:",omitempty"`
	Lab                                                                         Research
	Credit                                                                      Credit
	Belt                                                                        Conveyor
	Extended, Expanding, Bypassed, BypassPlan                                   bool
	Original                                                                    int
	Relocation                                                                  *MovePlan
	Lost                                                                        int
	Machines                                                                    [4]Machine
	Loss, Spares, SpareDue                                                      int
	SpareHold                                                                   bool
	Interval, Priority, Window                                                  int
	Review, ReviewDue, Reworked, FirstPass, Inspected, ReworkLimit, QualityLoss int
	QualitySeed                                                                 uint32
	Random                                                                      uint32
	Payroll                                                                     int64
	Fleet                                                                       []Vehicle
	Crossing                                                                    Crossing
	Jam                                                                         string
	LastMove                                                                    int
	Supply, Usage, Consumed                                                     [4]int
	UtilityCost                                                                 int64
	BayLimit, Truck, Bay, Stored, Arrival, UnloadAt                             int
	Status                                                                      string
	Layout                                                                      []Asset
	Quote                                                                       int64
	Approved                                                                    bool
	Warning, Progress                                                           string
	NextWork, Finish                                                            int
	Walk                                                                        []Point
	Target                                                                      int
	Hires                                                                       []Hire
	Staffing                                                                    string
	Ledger                                                                      []EntryCash
	Reserved                                                                    int64
}

func newSite(cash int64) *Site {
	return &Site{Crossing: Crossing{Lanes: 1}, Supply: [4]int{100, 60, 50, 45}, BayLimit: 36, Ledger: []EntryCash{{0, "Founding grant", cash}}}
}
func (s *Site) clone() *Site {
	c := *s
	if s.Relocation != nil {
		r := *s.Relocation
		c.Relocation = &r
	}
	c.Transfer.Path = slices.Clone(s.Transfer.Path)
	c.Transfer.Feed.Lots = slices.Clone(s.Transfer.Feed.Lots)
	c.Fleet = slices.Clone(s.Fleet)
	for i := range c.Fleet {
		c.Fleet[i].Motion = slices.Clone(c.Fleet[i].Motion)
		c.Fleet[i].Path = slices.Clone(c.Fleet[i].Path)
		c.Fleet[i].Feed.Lots = slices.Clone(c.Fleet[i].Feed.Lots)
	}
	c.Walk = slices.Clone(s.Walk)
	c.Layout = slices.Clone(s.Layout)
	c.Ledger = slices.Clone(s.Ledger)
	c.Hires = slices.Clone(s.Hires)
	return &c
}
func (w *World) pay(reason string, amount int64) {
	w.Cash += amount
	w.Site.Ledger = append(w.Site.Ledger, EntryCash{w.Time, reason, amount})
}
func (w *World) plan(a Action) error {
	if w.Portfolio != nil {
		switch a.Kind {
		case "RepeatPolicy", "Vehicle", "Staging", "Driver", "Balance", "Technicians", "Retire":
			return w.Portfolio.policy(a)
		case "Template":
			return w.blueprint(w.Portfolio.Estimate)
		case "Products":
			return w.selectProducts(a.Tool)
		case "Clear", "Undo":
			if !w.Site.Approved {
				w.Portfolio.Grant = 0
			}
		}
	}
	switch a.Kind {
	case "Bypass":
		return w.Site.bypass()
	case "Expand":
		return w.Site.expand()
	case "Relocate":
		return w.Site.movePlan(a)
	case "Cancel":
		if w.Site.Relocation != nil && w.Site.Reserved == 0 {
			w.Site.Relocation = nil
			w.Site.Approved = false
			w.Site.Quote = 0
			w.Site.Progress = ""
			return nil
		}
		return w.Site.edit(a)
	case "DrainBelt":
		if !w.Site.Belt.Live {
			return errors.New("no conveyor")
		}
		w.Site.Belt.Drain = true
	case "Conveyor":
		return w.Site.fitBelt()
	case "Rework":
		if a.Value < 0 || a.Value > 1 {
			return errors.New("invalid rework limit")
		}
		w.Site.ReworkLimit = a.Value
	case "Interval":
		w.Site.Interval = a.Value
	case "Priority":
		if a.Value < 0 || a.Value > 3 {
			return errors.New("invalid priority")
		}
		w.Site.Priority = a.Value
	case "Window":
		w.Site.Window = a.Value
	case "SpareHold":
		w.Site.SpareHold = a.Value == 1
	case "Power", "Water", "Air", "Waste":
		if a.Value < 0 || a.Value > 200 {
			return errors.New("out of range")
		}
		w.Site.Supply[slices.Index([]string{"Power", "Water", "Air", "Waste"}, a.Kind)] = a.Value
	case "Research", "Focus", "Upgrade":
		return w.researchPolicy(a)
	case "Lanes":
		if a.Value < 1 || a.Value > 2 {
			return errors.New("invalid lane capacity")
		}
		w.Site.Crossing.Lanes = a.Value
	case "BayLimit":
		if a.Value < 0 || a.Value > 36 || a.Value < w.Site.Bay {
			return errors.New("invalid bay capacity")
		}
		w.Site.BayLimit = a.Value
	case "Remove":
		return errors.New("occupied or commissioned asset requires a drained replacement")
	case "Staff":
		if a.Value < 0 || a.Value > len(roles) {
			return errors.New("invalid staffing target")
		}
		w.Site.Target = a.Value
	default:
		return w.Site.edit(a)
	}
	return nil
}

var roles = []string{"Installer", "Saw operator", "Grinder operator", "Assembler", "Inspector", "Cart driver", "Forklift driver", "Receiver", "Relief operator"}
var workshopRoles = []string{"Installer", "Technician", "Buyer", "Sales", "Planner", "Cart driver", "Forklift driver", "Receiver", "Relief operator"}
var names = []string{"June Park", "Lee Chen", "Joe Singh", "Liv Moore", "Ana Torres", "Tim Vega", "Ben Ellis", "Ian Brooks", "Polly Liu"}

func (w *World) manage() {
	site := w.Site
	if site.Lab.Budget > 0 {
		w.research()
	}
	if w.Portfolio != nil {
		defer w.runPortfolio()
	}
	if site.BypassPlan && !site.Approved && site.Quote == 0 {
		site.drain()
	}
	if site.Machines[0].Limit == 0 {
		site.equip(w.Mode)
	}
	defer func() {
		if w.Line != nil && w.Time != site.LastMove {
			site.LastMove = w.Time
			w.service()
			w.review()
			if !w.OffShift && !w.onBreak(6) {
				w.transport()
			}
			w.runCells()
			if w.Time%60 == 0 {
				w.collect(w.Time / 60)
			}
		}
	}()
	if site.Approved && site.Reserved == 0 {
		funds := w.Cash
		if w.Portfolio != nil {
			funds += w.Portfolio.Grant
		}
		if site.Quote > funds || site.inspect() != "" {
			site.Approved = false
			site.Warning = "Approval failed · check funds and access"
		} else {
			site.Reserved = site.Quote
			site.Warning = "Waiting for installer"
		}
	}
	hour := w.Time % 86400
	if w.Factory != nil && hour >= 28800 {
		hour -= 28800
	}
	if hour >= 28800 || hour >= 14400 && hour < 14400+w.BreakMinutes*60 {
		site.Staffing = "Manager off duty"
		return
	}
	posts := roles
	if w.Mode == "Workshop" {
		posts = workshopRoles
	}
	for len(site.Hires) > 0 && site.Hires[0].Due <= w.Time {
		h := site.Hires[0]
		site.Hires = site.Hires[1:]
		idx := slices.Index(posts, h.Role)
		if idx < 0 {
			idx = slices.Index(roles, h.Role) // hiring already in progress on older saves
		}
		if idx < 0 {
			site.Warning = "Unknown staff role"
			continue
		}
		w.People = append(w.People, Person{ID: len(w.People) + 1, Name: names[idx], Role: posts[idx], X: 1, Z: 9, Duty: "Available"})
	}
	site.Staffing = "Staff target met"
	if site.Target == 0 {
		site.Staffing = "Installer needed · choose a staffing policy"
	}
	if len(site.Hires) > 0 {
		site.Staffing = "Recruiting " + site.Hires[0].Role
	}
	for i := len(w.People) - 1 + len(site.Hires); i < site.Target; i++ {
		if w.Cash-site.Reserved < 2500 {
			site.Staffing = "Insufficient funds for " + posts[i]
			break
		}
		site.Hires = append(site.Hires, Hire{posts[i], w.Time + 120 + i*10})
		w.pay("Recruit "+posts[i], -2500)
		site.Staffing = "Recruiting " + site.Hires[0].Role
	}
	if site.Reserved > 0 && len(w.People) > 1 {
		if site.Relocation != nil {
			w.relocate()
		} else {
			w.install()
		}
	}
	if w.Portfolio != nil {
		return
	}
	w.positionCrew()
	w.receive()

}
func (w *World) install() {
	s := w.Site
	worker := &w.People[1]
	if s.NextWork > w.Time || worker.Role != "Installer" {
		return
	}
	s.Warning = ""
	// Finish the current walk and installation before taking a new bay request.
	active := -1
	if w.Mode == "Workshop" {
		for i, a := range s.Layout {
			if a.State == "Walking" || a.State == "Installing" || a.State == "Testing" {
				active = i
				break
			}
		}
	}
	for pass := 0; pass <= 1; pass++ {
		for i := range s.Layout {
			a := &s.Layout[i]
			if active >= 0 && i != active || a.State == "Live" || a.zone() != (pass == 1) {
				continue
			}
			if a.State == "Draft" {
				start := Point{worker.X / 2, worker.Z / 2}
				path := s.path("Aisle", start, a.Port, w.Mode == "Workshop")
				if w.Mode == "Workshop" && a.Kind == "Aisle" {
					if s.Greenfield && a.Point == gate && start == gate {
						path = []Point{gate}
					}
					for _, d := range directions {
						candidate := s.path("Aisle", start, a.Point.plus(d), true)
						if len(candidate) > 0 && (path == nil || len(candidate) < len(path)) {
							path = candidate
						}
					}
				}
				if len(path) == 0 {
					s.Warning = "No installer route"
					return
				}
				s.Walk = path[1:]
				a.State = "Walking"
				duration := 3
				if a.zone() {
					duration = 25
					if w.Factory != nil {
						duration = worker.handlingSeconds(duration)
					}
				}
				s.Finish = w.Time + len(s.Walk)*2 + duration
			}
			s.Progress = a.key() + " · " + a.State
			worker.Duty = s.Progress
			s.NextWork = w.Time + 1
			if w.Mode == "Workshop" && len(s.Walk) > 0 {
				if worker.Walking {
					worker.X = 2*worker.WalkTo.X + 1
					worker.Z = 2*worker.WalkTo.Z + 1
					worker.Walking = false
					s.Walk = s.Walk[1:]
				}
				if len(s.Walk) > 0 {
					duration := 2 + worker.Fatigue/10000
					if w.startWalk(worker, s.Walk[0], duration) {
						s.Finish += duration - 2
					} else {
						s.Finish++
					}
					s.NextWork = worker.NextWalk
					return
				}
			}
			if len(s.Walk) > 0 {
				worker.X = 2*s.Walk[0].X + 1
				worker.Z = 2*s.Walk[0].Z + 1
				s.Walk = s.Walk[1:]
				s.NextWork = w.Time + 2
				return
			}
			if w.Time < s.Finish {
				if w.Factory != nil {
					worker.handlingPractice()
				}
				a.State = "Installing"
				if w.Time+2 >= s.Finish {
					a.State = "Testing"
				}
				return
			}
			if slices.Contains(equipment[:], a.Kind) && len(s.path("Services", gate, a.Port, true)) == 0 {
				a.State = "Test failed"
				s.Progress = "Test failed · connect services"
				s.Approved = false
				s.Reserved = 0
				a.State = "Draft"
				return
			}
			a.State = "Live"
			if w.Mode == "Workshop" && supportTool(a.Kind) {
				if a.Kind == "Dispatch rack" {
					w.Portfolio.Staging = 8
				}
			} else if w.Mode == "Workshop" && a.zone() && !rack(a.Kind) && !infrastructure(a.Kind) && a.Kind != "Feeder" && a.Kind != "Annex store" {
				w.Portfolio.Tools = append(slices.Clone(w.Portfolio.Tools), a.key())
				w.discover()
			}
			w.pay("Install "+a.key(), -a.Cost)
			if p := w.Portfolio; p != nil && p.Grant > 0 {
				grant := min(p.Grant, a.Cost)
				p.Paid += grant
				p.Grant -= grant
				w.pay("Expansion grant", grant)
			}
			s.Reserved -= a.Cost
			s.Quote -= a.Cost
			if a.Widen {
				for k := range s.Layout {
					b := &s.Layout[k]
					if b.Kind == "Aisle" && b.Point == a.Point {
						b.Narrow = false
						b.Cost += a.Cost
					}
				}
				s.Layout = slices.Delete(s.Layout, i, i+1)
			}
			if s.Belt.Planned && s.Reserved == 35000 {
				s.Belt.Planned = false
				s.Belt.Live = true
				s.Reserved -= 35000
				s.Quote -= 35000
				w.pay("Install conveyor", -35000)
			}
			if s.Expanding && s.Reserved == 50000 {
				w.pay("East hall", -50000)
				s.Quote = 0
				s.Reserved = 0
				s.Expanding = false
				s.Extended = true
				s.Supply[0] += 40
			}
			if s.Reserved == 0 {
				s.Progress = "Commissioned"
				worker.Duty = "Available"
				s.Approved = false
			}
			return
		}
	}
}
