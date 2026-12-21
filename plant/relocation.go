package plant

import (
	"errors"
	"fmt"
	"slices"
)

type MovePlan struct {
	Index, Cell, Seconds int
	Target               Asset
}

func (s *Site) draining(i int) bool {
	return s.Relocation != nil && s.Approved && s.Relocation.Cell == i
}
func (s *Site) movePlan(a Action) error {
	cell := slices.Index(equipment[:], a.Tool)
	if cell < 0 || s.Quote != 0 || s.Approved || s.Belt.Live && cell < 2 {
		return errors.New("choose an independent commissioned machine")
	}
	draft := s.clone()
	for i, x := range s.Layout {
		if x.Kind != a.Tool || x.State != "Live" {
			continue
		}
		draft.Layout = slices.Delete(draft.Layout, i, i+1)
		if err := draft.place(a.Tool, Point{a.X, a.Z}, a.Value); err != nil {
			return err
		}
		target := draft.Layout[len(draft.Layout)-1]
		if draft.inspect() != "" || len(s.path("Services", gate, target.Port, true)) == 0 {
			return errors.New("provide access and services before relocating")
		}
		s.Relocation = &MovePlan{i, cell, 90, target}
		s.Quote = 12500
		s.Progress = fmt.Sprintf("%s · drain inbound loads and job · port %v → %v · 90 s offline", a.Tool, x.Port, target.Port)
		return nil
	}
	return errors.New("machine unavailable")
}
func (w *World) relocate() {
	s := w.Site
	r := s.Relocation
	old := s.Layout[r.Index]
	if w.Line != nil {
		c := w.Line.Cells[r.Cell]
		if c.Active > 0 || c.BlockedLot > 0 || w.queued(route[r.Cell]) > 0 {
			s.Progress = "Draining " + old.Kind
			return
		}
		for _, v := range s.Fleet {
			if v.Lot != 0 && (v.End == old.Port || v.Origin == old.Port) {
				return
			}
		}
	}
	if len(s.path("Services", gate, r.Target.Port, true)) == 0 {
		s.Warning = "Move blocked · original retained"
		return
	}
	if !w.walk(&w.People[1], r.Target.Port) {
		return
	}
	s.Progress = fmt.Sprintf("Moving %s · %d s left", old.Kind, r.Seconds)
	r.Seconds--
	s.Lost++
	if r.Seconds > 0 {
		return
	}
	r.Target.State = "Live"
	s.Layout[r.Index] = r.Target
	w.pay("Relocate "+old.Kind, -s.Reserved)
	s.Quote = 0
	s.Reserved = 0
	s.Approved = false
	s.Progress = "Recommissioned"
	s.Relocation = nil
}
