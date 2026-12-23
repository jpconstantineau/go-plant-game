package plant

import (
	"fmt"
	"slices"
	"strings"
)

type Industry struct {
	Conflicts, Campaigns, Rushes, SpillSeconds, NarrowWait int    `json:",omitempty"`
	Decision                                               string `json:",omitempty"`
	ReleaseJob, GaugeUses, Calibrations, Releases          int
	BranchLocks                                            map[int]*LaneLocks `json:",omitempty"`
	PadUntil, ElbowUntil                                   [76]int
	ToolLife                                               map[string]int
	FirstReview                                            int
	Developed                                              []string
	Design                                                 string
	Engineering, Review, Promoted, Expedites, Office       int
	Other                                                  []Person
	RetiredPay                                             int64
	Absences, Turnover, Handoffs                           int
	Setter                                                 string
	Dies                                                   map[string]int
	Regrinds, Inspected, Rejected, Recounts, Manifests     int
	Trailer, ReturnAt                                      int
	Road                                                   [2]int
	Detours, GateWait, Turns, PadWait                      int
}

const (
	engineer = 10 + iota
	expediter
	inspector
	inventory
	shipping
	setter
	electrician
	releaseInspector
)

var specialists = []string{"Product engineer", "Expediter", "Incoming inspector", "Inventory clerk", "Shipping clerk", "Tool setter", "Electrical technician", "Release inspector"}

func (w *World) shiftEnd() int {
	if w.Factory != nil {
		return 960
	}
	return 480
}
func (w *World) departments() {
	f := w.Factory
	if len(w.People) < 10 || w.OffShift {
		return
	}
	if len(w.People) == 10 {
		w.People[2].Role = "Mechanical technician"
		for _, role := range specialists {
			w.Site.Credit.protect(w.Cash-w.Site.Reserved, 2500, w.pay)
			w.pay("Recruit "+role, -2500)
			w.People = append(w.People, Person{ID: len(w.People) + 1, Role: role, Trade: role, Name: fmt.Sprintf("Staff %02d", len(w.People)+1), X: 1, Z: 9, Specialist: true})
		}
		f.Dies = map[string]int{}
		f.ToolLife = map[string]int{}
	}
	if w.onBreak(10) {
		return
	}
	for i, key := range []string{"Receiving", w.countAt(), "Shipping"} {
		p := &w.People[inspector+i]
		if w.walk(p, w.Site.asset(key).Port) && p.Duty == "Walk to station" {
			p.Duty = "Available"
		}
	}
	if f.ReleaseJob != 0 {
		j := &w.Market.Jobs[f.ReleaseJob-1]
		p := &w.People[releaseInspector]
		if w.walk(p, w.Site.asset(j.station(len(j.Operations)-1)).Port) {
			p.Duty = "Release · " + j.Recipe.Name
		}
	}
	if f.Setter != "" {
		if a := w.Site.asset(f.Setter); a != nil {
			p := &w.People[setter]
			if w.walk(p, a.Port) {
				p.Duty = "Fit tooling · " + f.Setter
			}
		}
	}
}
func (w *World) swapShift() {
	f := w.Factory
	// Seat numbers route duties. Each relief worker has their own pay, badge and experience.
	for len(f.Other) < len(w.People) {
		i := len(f.Other)
		p := w.People[i]
		f.Other = append(f.Other, Person{ID: i + 1, Name: p.Name + " B", Role: p.Role, Trade: p.Trade, Specialist: p.Specialist})
		w.Site.Credit.protect(w.Cash-w.Site.Reserved, 2500, w.pay)
		w.pay("Relief recruitment", -2500)
	}
	w.People, f.Other = f.Other, w.People
	f.Handoffs++
	w.travel = nil
	// The relieved installer must walk from the entrance before continuing.
	if len(w.People) > 1 && w.Site.Reserved > 0 {
		for _, a := range w.Site.Layout {
			if a.State == "Installing" || a.State == "Walking" || a.State == "Testing" {
				path := w.Site.path("Aisle", gate, a.Port, true)
				if len(path) > 0 {
					w.Site.Walk = path[1:]
					w.Site.Finish = max(w.Site.Finish, w.Time) + len(w.Site.Walk)*2
				}
				break
			}
		}
	}
	for i := range w.People {
		p := &w.People[i]
		if i >= 10 && !p.Specialist {
			p.Role = "Workshop relief"
		}
		p.Post = 0
		p.X, p.Z, p.Fatigue, p.NextWalk = 1, 9, 0, w.Time
		p.Duty = "Available"
		p.MentorID, p.Teaching, p.Walking, p.Finishing = 0, false, false, false
		f.Other[i].Duty = "Off shift"
		f.Other[i].Walking = false
	}
	// An absence delays cover. A departure replaces a qualified worker with a novice.
	if len(w.People) > releaseInspector+1 {
		i := releaseInspector + 1 + w.Site.draw(uint32(len(w.People)-releaseInspector-1))
		p := &w.People[i]
		if f.Handoffs%5 == 0 {
			f.Turnover++
			f.RetiredPay += p.Wages
			*p = Person{ID: i + 1, Name: fmt.Sprintf("New hire %d", f.Turnover), Trade: p.Trade, Role: "Workshop relief", X: 1, Z: 9}
			w.pay("Replacement hire", -2500)
			p.NextWalk = w.Time + 1800
			p.AbsentUntil = p.NextWalk
			p.Duty = "Recruiting replacement"
		} else if w.Site.draw(4) == 0 {
			f.Absences++
			p.NextWalk = w.Time + 900
			p.AbsentUntil = p.NextWalk
			p.Duty = "Absent · delayed start"
		}
	}
}
func (w *World) office(t int) bool {
	f := w.Factory
	if len(w.People) <= electrician || w.OffShift || w.onBreak(3) {
		return false
	}
	for _, i := range []int{3, 4, 5} {
		w.People[i].Duty = "Available"
	}
	// A single sales desk qualifies the offer, planning checks the route and purchasing prices it.
	if t >= f.FirstReview && t >= w.Portfolio.NextOrder && t%1440 <= 880 && f.Office < 9 {
		i := []int{4, 5, 3}[f.Office/3]
		w.People[i].Duty = []string{"Review inquiries", "Check routing", "Price material"}[f.Office/3]
		if w.serviceMinute(i) {
			f.Office++
		}
	}
	if f.Design == "" && t%5 == 0 {
		for _, p := range factoryProducts() {
			if w.developing(p.Recipe.Code) && len(w.missingTools(p.Recipe)) == 0 {
				f.Design = p.Recipe.Code
				break
			}
		}
	}
	if f.Design != "" {
		w.People[engineer].Duty = "Develop · " + f.Design
		if w.serviceMinute(engineer) {
			f.Engineering++
		}
		if f.Engineering >= 120 {
			f.Developed = append(f.Developed, f.Design)
			f.Design = ""
			f.Engineering = 0
			w.discover()
		}
	} else {
		w.People[engineer].Duty = "Survey available processes"
	}
	if w.serviceMinute(expediter) {
		f.Review++
	}
	if f.Review >= 5 {
		f.Review = 0
		chosen, best := 0, 61
		for _, j := range w.Market.Jobs {
			if j.Order == 0 || j.Cancelled || j.Depart != 0 {
				continue
			}
			o := w.Market.Orders[j.Order-1]
			slack := o.Due - t - 10
			if o.Priority {
				slack -= 45
			}
			for i, op := range j.Operations {
				if op.Output == 0 {
					slack -= j.Recipe.Steps[i].Minutes * j.units()
				}
			}
			if slack < best {
				chosen, best = j.ID, slack
			}
		}
		if chosen != 0 && chosen != f.Promoted {
			f.Expedites++
		}
		f.Promoted = chosen
		w.People[expediter].Duty = "Check due dates"
		if chosen != 0 {
			w.People[expediter].Duty = fmt.Sprintf("Expedite job %d", chosen)
		}
	}
	return f.Office >= 9
}

// Index order stays stable everywhere else, including lot claims and in-flight work.
func (w *World) queue() []int {
	q := make([]int, len(w.Market.Jobs))
	for i := range q {
		q[i] = i
	}
	if f := w.Factory; f != nil && f.Promoted > 1 && f.Promoted <= len(q) {
		i := f.Promoted - 1
		copy(q[1:i+1], q[:i])
		q[0] = i
	}
	return q
}
func (p *Person) experience(tool string) *Practice {
	for i := range p.Skills {
		if p.Skills[i].Job == tool || p.Skills[i].Job == "" {
			p.Skills[i].Job = tool
			return &p.Skills[i]
		}
	}
	return nil
}

type Practice struct {
	Seconds int
	Job     string
	Minutes int
}

func (w *World) cycle(op *Operation, step Step) int {
	if w.Factory == nil || op.Operator == 0 {
		return step.Minutes
	}
	skill := w.People[op.Operator-1].experience(step.Tool)
	if skill == nil {
		return step.Minutes
	}
	return step.Minutes + (step.Minutes*max(0, 60-skill.Minutes)+119)/120
}
func (w *World) toolReady(key string, st Step, j *Job) bool {
	f := w.Factory
	if f == nil || !slices.Contains([]string{"Bender", "Punch", "Press", "Gear cutter", "Rail punch", "Tank crimper", "Terminal crimper", "Tube bender", "Rivet press", "Bushing press"}, st.Tool) {
		return true
	}
	if f.Setter != "" && f.Setter != key {
		return false
	}
	if f.Setter == "" {
		left := f.ToolLife[key]
		if left >= j.units() && w.Market.Last[key] == fixture(j.Recipe, st) {
			return true
		}
		f.Setter = key
		if left < j.units() && w.Market.Last[key] != "" {
			f.Regrinds++
			f.Dies[key] = -8
		} else {
			f.Dies[key] = -2
		}
		return false
	}
	if !w.atPost(setter, w.Site.asset(key).Port) {
		return false
	}
	if f.Dies[key] < 0 && w.serviceMinute(setter) {
		f.Dies[key]++
	}
	return f.Dies[key] == 0
}
func (w *World) consumeDie(key string, n int) {
	f := w.Factory
	if f == nil {
		return
	}
	if f.Setter == key {
		if f.ToolLife[key] < n {
			f.ToolLife[key] = 6
		}
		f.Setter = ""
		w.People[setter].Duty = "Available"
	}
	if f.ToolLife[key] > 0 {
		f.ToolLife[key] -= n
	}
}
func (w *World) maintenanceIndex(a *Asset) int {
	if w.Factory != nil && a != nil && len(w.People) > electrician && (strings.Contains(a.Kind, "Electrical") || slices.Contains([]string{"Wiring", "Calibration", "Circuit test", "Cure oven", "Run stand", "Balancer"}, a.Kind)) {
		return electrician
	}
	return 2
}

// Service tasks carry fractional progress between attended minutes. The
// learning curve is shared with machine operators. Fixed physical travel,
// oven dwell and road closures do not accelerate with practice.
func (w *World) serviceMinute(i int) bool {
	if w.Factory == nil {
		return true
	}
	p := &w.People[i]
	skill := p.experience(p.Role)
	if skill == nil {
		return true
	}
	p.Effort += 12000 / (120 + max(0, 60-skill.Minutes))
	skill.Minutes++
	if p.Effort < 100 {
		return false
	}
	p.Effort -= 100
	return true
}
func (p *Person) handlingSeconds(base int) int {
	skill := p.experience(p.Role)
	if skill == nil {
		return base
	}
	return base + (base*max(0, 60-skill.Minutes)+119)/120
}
func (p *Person) handlingPractice() {
	if skill := p.experience(p.Role); skill != nil {
		skill.Seconds++
		if skill.Seconds == 60 {
			skill.Seconds = 0
			skill.Minutes++
		}
	}
}
