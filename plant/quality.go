package plant

func (w *World) inspect(input int) {
	s := w.Site
	l := w.Line
	c := &l.Cells[3]
	attempt := l.Lots[input-1].Attempt
	if attempt == 0 {
		s.Inspected++
	}
	s.QualitySeed = 1664525*s.QualitySeed + 1013904223
	risk := min(25, w.People[4].Fatigue/750)
	failed := int(s.QualitySeed%1000) < risk || w.Mode == "Defects" && s.Inspected == 1 && attempt == 0
	if !failed {
		if attempt == 0 {
			s.FirstPass++
		}
		return
	}
	lot := &l.Lots[c.BlockedLot-1]
	lot.Place = "Held"
	lot.Claim = 0
	lot.Attempt = attempt
	s.Review = lot.ID
	s.ReviewDue = w.Time + 60
	l.Held++
	c.BlockedLot = 0
}
func (w *World) review() {
	s := w.Site
	l := w.Line
	if s.Review == 0 || w.Time < s.ReviewDue || w.operator(3) < 0 {
		return
	}
	lot := &l.Lots[s.Review-1]
	if lot.Attempt < s.ReworkLimit {
		lot.Place = "Reworked"
		s.Reworked++
		id := l.add("Pump", "Queue", 1, lot.Cost, lot.ID)
		l.Lots[id-1].Attempt = lot.Attempt + 1
		w.pay("Rework", -400)
	} else {
		lot.Place = "Rejected"
		s.QualityLoss++
		l.Released--
		for i, k := range inputs {
			l.add(k, "Stores", 1, costs[i])
			s.Stored++
		}
		w.pay("Replace rejected kit", -6400)
	}
	s.Review = 0
	l.Held--
}

// A failed in-process check keeps the work clamped. The same qualified
// operator needs one minute to gauge it and two to correct it. No second
// material issue, no second risk roll, and no output until correction.
func (w *World) inspectWork(op *Operation) {
	s := w.Site
	s.Inspected++
	risk := min(15, max(0, (w.People[op.Operator-1].Fatigue-5400)/600))
	s.QualitySeed = 1664525*s.QualitySeed + 1013904223
	if int((uint64(s.QualitySeed)*100)>>32) >= risk {
		s.FirstPass++
		return
	}
	op.Rework = 3
	op.End += op.Rework
	w.Portfolio.ReworkMinutes += op.Rework
	w.pay("Correct fixture · "+op.Station, -250)
}
