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
	flow := map[Point][4]int{}
	for i, r := range requests {
		a := s.asset(r.Tool)
		if a == nil {
			blocked[i] = "Machine unavailable"
			continue
		}
		path := s.path("Services", gate, a.Port, true)
		if len(path) == 0 {
			blocked[i] = "Disconnected"
			continue
		}
		for j, n := range r.Need {
			if n > portRating[j] {
				blocked[i] = utilityNames[j] + " port"
				break
			}
			if n+s.Usage[j] > s.Supply[j] {
				blocked[i] = utilityNames[j] + " capacity"
				break
			}
			for _, p := range path {
				if n+flow[p][j] > lineRating[j] {
					blocked[i] = utilityNames[j] + " link"
					break
				}
			}
			if blocked[i] != "" {
				break
			}
		}
		if blocked[i] != "" {
			continue
		}
		for j, n := range r.Need {
			s.Usage[j] += n
			for _, p := range path {
				v := flow[p]
				v[j] += n
				flow[p] = v
			}
		}
	}
	return blocked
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
