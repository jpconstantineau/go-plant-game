package plant

func (p Person) qualified(skill string) bool {
	return p.Trade == skill || p.SecondTrade == skill
}

// Only idle, installed specialist stations can host practice. Do not
// preempt a reserved machine or take a teacher away from their post.
func (w *World) needsOperator(kind string) bool {
	for _, j := range w.Market.Jobs {
		if !j.Released || j.Cancelled || j.Ready != 0 {
			continue
		}
		for i, op := range j.Operations {
			if op.Station == "" && op.End == 0 && j.Recipe.Steps[i].Tool == kind {
				return true
			}
		}
	}
	return false
}

func (w *World) selectTraining() {
	for i := 10; i < len(w.People); i++ {
		p := &w.People[i]
		if p.Teaching || p.MentorID != 0 {
			p.Duty = "Available"
		}
		p.Teaching = false
		p.MentorID = 0
	}
	for i := 10; i < len(w.People); i++ {
		p := &w.People[i]
		if p.Role != "Workshop relief" || p.SecondTrade != "" || w.onBreak(i) {
			continue
		}
		for k := 10; k < len(w.People); k++ {
			teacher := &w.People[k]
			a := w.Site.asset(teacher.Role)
			if a == nil || a.Cost == 0 || a.State != "Live" || teacher.Teaching || w.onBreak(k) || !w.atPost(k, a.Port) || a.RepairLeft > 0 || a.OutputLot != 0 || w.occupied(a.key()) || w.needsOperator(a.Kind) {
				continue
			}
			skill := trade(a.Kind)
			if p.qualified(skill) || !teacher.qualified(skill) || p.Learning != "" && p.Learning != skill {
				continue
			}
			p.Learning = skill
			p.MentorID = teacher.ID
			teacher.Teaching = true
			teacher.Duty = "Mentor · " + p.Name
			break
		}
	}
}

func (w *World) study() {
	for i := 10; i < len(w.People); i++ {
		p := &w.People[i]
		if p.MentorID == 0 {
			continue
		}
		m := &w.People[p.MentorID-1]
		port := w.Site.asset(m.Role).Port
		if !w.atPost(i, port) || !w.atPost(m.ID-1, port) || p.StudyAt == w.Time {
			continue
		}
		p.Duty = "Training · " + p.Learning
		p.StudyAt = w.Time
		p.Study++
		if p.Study == 1800 {
			p.SecondTrade = p.Learning
			p.Learning = ""
			p.MentorID = 0
			m.Teaching = false
			p.Duty = "Qualified · " + p.SecondTrade
			m.Duty = "Available"
		}
	}
}
