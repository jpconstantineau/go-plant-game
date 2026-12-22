package plant

type Load struct {
	Tool string
	Need [4]int
}

var utilityNames = [4]string{"Electricity", "Water", "Air", "Waste"}
var lineRating = [4]int{160, 60, 50, 45}
var portRating = [4]int{80, 40, 40, 30}

// Requests arrive in protection order. Reject the full set before reserving any branch.
func (s *Site) Allocate(requests []Load) []string {
	blocked := make([]string, len(requests))
	s.Usage = [4]int{}
	flow := serviceFlow{}
	for i, r := range requests {
		blocked[i] = flow.reserve(s, r)
	}
	return blocked
}

type serviceFlow map[Point][4]int

func (flow serviceFlow) reserve(s *Site, r Load) string {
	a := s.asset(r.Tool)
	if a == nil {
		return "Machine unavailable"
	}
	path := s.path("Services", gate, a.Port, true)
	if len(path) == 0 {
		return "Disconnected"
	}
	for j, n := range r.Need {
		if n > portRating[j] {
			return utilityNames[j] + " port"
		}
		if n+s.Usage[j] > s.Supply[j] {
			return utilityNames[j] + " capacity"
		}
		for _, p := range path {
			if n+flow[p][j] > lineRating[j] {
				return utilityNames[j] + " link"
			}
		}
	}
	for j, n := range r.Need {
		s.Usage[j] += n
		for _, p := range path {
			v := flow[p]
			v[j] += n
			flow[p] = v
		}
	}
	return ""
}

// Protect auxiliary services, then running jobs, then starts. Allocate
// all four utilities atomically so a rejected job strands no capacity.
func (w *World) beginServices() serviceFlow {
	s := w.Site
	s.Usage = [4]int{}
	f := serviceFlow{}
	if a := s.asset("Maintenance bay"); a != nil && a.State == "Live" {
		f.reserve(s, Load{a.key(), [4]int{20}})
	}
	a := s.asset("Transfer belt")
	s.BeltPowered = a != nil && a.State == "Live" && f.reserve(s, Load{a.key(), [4]int{5}}) == ""
	return f
}
func (flow serviceFlow) supply(s *Site, station string) string {
	a := s.asset(station)
	if a == nil {
		return "Missing unit"
	}
	need := [4]int{30, 0, 5, 0}
	switch a.Kind {
	case "Coater":
		need = [4]int{30, 30, 20, 25}
	case "Grinder", "Lathe", "Mill", "Gear cutter":
		need = [4]int{30, 15, 10, 5}
	case "Press", "Bender", "Packer":
		need[2] = 25
	}
	return flow.reserve(s, Load{station, need})
}

// Cents per kWh or per hour of sustained flow at one rate unit.
// Accumulate before rounding so suspending a machine cannot change its bill.
func (s *Site) ConsumptionCharge(consumed [4]int) int64 {
	var total int64
	for j, n := range consumed {
		total += int64(n) * []int64{12, 2, 3, 4}[j]
	}
	return total / 3600
}
func (w *World) meter() {
	s := w.Site
	for j, n := range s.Usage {
		s.Consumed[j] += n
	}
	total := s.ConsumptionCharge(s.Consumed)
	if total > s.UtilityCost {
		w.pay("Utilities", s.UtilityCost-total)
		s.UtilityCost = total
	}
}
